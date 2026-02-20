# 錯誤報告：CLI Eval 整合問題

**日期**: 2026-02-20
**狀態**: 根因分析完成

## 問題清單

### 問題 1: Consensus Detection 失敗 - 缺少 Structured Data

**現象**:
- 日誌顯示 `missing structured data for agent: conservative_agent`
- Consensus engine 拿不到 structured data,直接 fallback 到 "assuming consensus"
- Agents 返回純文字回應而非 structured JSON

**根因**:
ResponseSchema 在 `buildEvaluationRequest` → `pool.ExecuteParallel` → `provider.Complete` 的呼叫鏈中完全遺失。

**影響範圍**:
- 所有 CLI eval 命令執行時都無法進行 structured consensus detection
- 系統 fallback 到 graceful degradation 模式,視為達成 consensus(誤判)

---

### 問題 2: 沒有 Consensus Summary 輸出

**現象**:
- 使用者看不到共識摘要區塊
- 無法得知 agreement ratio、confidence、divergent points 等關鍵資訊

**根因**:
因為 consensus detection 失敗後 fallback,`result.ConsensusResult` 為 nil(見 orchestrator.go:198),導致 formatter 無法輸出 consensus summary。

**影響範圍**:
- CLI 輸出不完整,使用者無法理解評估結果品質
- 無法判斷是真正達成共識還是系統 fallback

---

### 問題 3: Log 和結果混在一起

**現象**:
- INFO/WARN/ERROR 日誌和格式化結果都輸出到 stdout
- 使用者難以分離結構化資料和除錯資訊

**根因**:
`logger/logger.go:56` 硬編碼輸出到 `os.Stdout`,而 `cmd/cli/main.go` 和 `commands/root.go` 都沒有明確設定 stderr 輸出。

**影響範圍**:
- CLI 輸出混亂,無法做 pipeline 處理(如 `magi eval topic | jq`)
- 日誌和結果無法分流到不同檔案

---

## 根因分析

### 呼叫鏈完整追蹤

```
1. internal/cli/commands/eval.go:93-96
   ├─ buildEvaluationRequest(cfg, topic, timeout)
   └─ 建立 core.EvaluationRequest
      ├─ 從 config.Agent 轉換成 core.AgentConfig
      └─ [問題點] 沒有設定 ResponseSchema

2. pkg/core/orchestrator.go:134
   ├─ agentPool := NewAgentPool(req.Agents, factory, timeout)
   └─ 傳入 core.AgentConfig[],不含 ResponseSchema

3. pkg/core/pool.go:66-72
   ├─ 建立 providers.CompletionRequest
   └─ [問題點] CompletionRequest.ResponseSchema 欄位未被設定

4. pkg/providers/openai.go:158-172 (或 anthropic.go:152-162)
   ├─ 檢查 req.ResponseSchema != nil
   └─ [結果] 因為是 nil,跳過 structured output 設定

5. pkg/consensus/structured.go:47-49
   ├─ 檢查 resp.StructuredData == nil
   └─ [結果] 返回錯誤: "missing structured data for agent: ..."

6. pkg/core/orchestrator.go:186-206
   ├─ consensusErr != nil
   └─ [Fallback] 返回 ConsensusResult = nil 的成功結果
```

### 斷點總結

| 環節 | 應該發生的事 | 實際發生的事 | 影響 |
|------|------------|------------|------|
| buildEvaluationRequest | 設定 agent 的 ResponseSchema | 只轉換基本欄位(Name, Provider, Model, SystemPrompt, Temperature) | AgentConfig 不含 schema 資訊 |
| AgentPool.ExecuteParallel | 從 AgentConfig 讀取 schema 並傳給 provider | CompletionRequest 沒有填入 ResponseSchema 欄位 | Provider 不知道要返回 structured output |
| Provider.Complete | 根據 schema 設定 API request body | 因為 schema=nil,跳過 structured output 設定 | API 返回純文字 |
| StructuredConsensusEngine | 從 StructuredData 提取 conclusion/confidence | StructuredData=nil,返回錯誤 | Consensus detection 失敗 |
| Orchestrator.Evaluate | 返回帶有 ConsensusResult 的結果 | 捕捉錯誤後 fallback,ConsensusResult=nil | Formatter 無法顯示 consensus summary |

---

## 測試盲點分析

### 為什麼現有測試沒有捕捉到

#### 1. Unit Test 盲點

**pkg/core/pool_test.go**:
- 使用 mock provider 直接返回 StructuredData(第 96 行)
- 沒有驗證 CompletionRequest 是否包含 ResponseSchema
- Mock provider 不需要 schema 就能返回 structured data,掩蓋了問題

**pkg/providers/openai_test.go / anthropic_test.go**:
- 測試中明確傳入 ResponseSchema(openai_test.go:185)
- 但 pool.go 的實際呼叫路徑沒有傳入,測試沒有覆蓋到真實整合情境

#### 2. Integration Test 盲點

**pkg/core/orchestrator_integration_test.go**:
- 使用 `structuredMockProvider` 直接在 `Complete` 方法中硬編碼 StructuredData(第 34-38 行)
- Mock provider 完全忽略 `req.ResponseSchema`,不管有沒有都返回 structured data
- 測試假設 provider 永遠返回正確格式,沒有驗證 request 本身是否正確

#### 3. CLI Test 盲點

**internal/cli/commands/eval_test.go**:
- 只測試命令結構和 flag 解析(TestEvalCommand)
- `TestEvalCommandExecution` 只測試到 `buildEvaluationRequest`,沒有執行完整的 orchestrator flow
- 沒有 end-to-end 測試從 CLI → Orchestrator → Provider → Consensus Engine 的完整路徑

### 缺少的測試類型

1. **Contract Test**: 驗證 `buildEvaluationRequest` 返回的 `EvaluationRequest` 符合 orchestrator 的期望
2. **Integration Test with Real Provider Interface**: 不使用 mock,而是使用 spy/stub 驗證 provider 收到的 request 參數
3. **End-to-End CLI Test**: 從 `magi eval` 命令執行到最終輸出的完整測試
4. **Negative Test**: 測試當 provider 返回 plain text(無 structured data)時,consensus engine 是否正確處理或報錯

---

## 改善方案

### 修復 1: 在 buildEvaluationRequest 中設定 ResponseSchema

**檔案**: `internal/cli/commands/eval.go`

**位置**: `buildEvaluationRequest` 函數,agents 轉換迴圈(151-161 行)

**修改**:
```go
// Define the standard response schema for structured consensus
responseSchema := &providers.ResponseSchema{
    Type: "object",
    Required: []string{"conclusion", "confidence", "reasoning"},
    Properties: map[string]providers.SchemaProperty{
        "conclusion": {
            Type:        "string",
            Description: "Final conclusion or answer to the topic",
        },
        "confidence": {
            Type:        "number",
            Description: "Confidence level from 0.0 to 1.0",
        },
        "reasoning": {
            Type:        "array",
            Description: "List of key reasoning points",
        },
        "concerns": {
            Type:        "array",
            Description: "List of concerns or caveats",
        },
        "alternatives": {
            Type:        "array",
            Description: "Alternative viewpoints considered",
        },
    },
}

for i := 0; i < len(cfg.Agents) && i < maxAgents; i++ {
    agent := cfg.Agents[i]
    agents = append(agents, core.AgentConfig{
        Name:           agent.Name,
        Provider:       agent.Provider,
        Model:          agent.Model,
        SystemPrompt:   agent.SystemPrompt,
        Temperature:    agent.Temperature,
        ResponseSchema: responseSchema,  // Add this field
        Extra:          make(map[string]interface{}),
    })
}
```

**相關修改**:
需要在 `pkg/core/models.go` 的 `AgentConfig` 結構中新增 `ResponseSchema` 欄位:
```go
type AgentConfig struct {
    Name           string
    Provider       string
    Model          string
    SystemPrompt   string
    Temperature    float64
    ResponseSchema *providers.ResponseSchema  // Add this field
    Extra          map[string]interface{}
}
```

**相關修改**:
需要在 `pkg/core/pool.go:66-72` 的 buildCompletionRequest 中傳遞 schema:
```go
req := providers.CompletionRequest{
    Prompt:         topic,
    SystemPrompt:   agent.SystemPrompt,
    Model:          agent.Model,
    Temperature:    agent.Temperature,
    MaxTokens:      0,
    ResponseSchema: agent.ResponseSchema,  // Add this line
}
```

---

### 修復 2: Logger 輸出重定向到 stderr

**檔案**: `internal/cli/commands/root.go`

**位置**: `initLogger` 函數(102-141 行)

**修改**:
```go
func initLogger() error {
    // ... existing level parsing ...

    // Create logger config
    config := zap.NewProductionConfig()
    config.Level = zap.NewAtomicLevelAt(level)
    config.Encoding = "console"
    config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

    // [NEW] Redirect output to stderr instead of stdout
    config.OutputPaths = []string{"stderr"}
    config.ErrorOutputPaths = []string{"stderr"}

    // Build logger
    zapLogger, err := config.Build()
    if err != nil {
        return err
    }

    // Set global logger
    logger.SetLogger(zapLogger)

    return nil
}
```

---

### 修復 3: 新增測試

#### Test 1: Contract Test for buildEvaluationRequest

**檔案**: `internal/cli/commands/eval_test.go`

**新增測試**:
```go
func TestBuildEvaluationRequest_IncludesResponseSchema(t *testing.T) {
    cfg := &config.Config{
        Agents: []config.AgentConfig{
            {
                Name:         "test_agent",
                Provider:     "openai",
                Model:        "gpt-4",
                SystemPrompt: "Test prompt",
                Temperature:  0.7,
            },
        },
    }

    req, err := buildEvaluationRequest(cfg, "Test topic", 30*time.Second)

    require.NoError(t, err)
    require.Len(t, req.Agents, 1)

    // Verify ResponseSchema is set
    assert.NotNil(t, req.Agents[0].ResponseSchema)
    assert.Equal(t, "object", req.Agents[0].ResponseSchema.Type)
    assert.Contains(t, req.Agents[0].ResponseSchema.Required, "conclusion")
    assert.Contains(t, req.Agents[0].ResponseSchema.Required, "confidence")
    assert.Contains(t, req.Agents[0].ResponseSchema.Required, "reasoning")
}
```

#### Test 2: Integration Test with Request Verification

**檔案**: `pkg/core/pool_test.go`

**新增測試**:
```go
// spyProvider records the requests it receives
type spyProvider struct {
    receivedRequests []providers.CompletionRequest
    response         *providers.CompletionResponse
}

func (p *spyProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
    p.receivedRequests = append(p.receivedRequests, req)
    return p.response, nil
}

func (p *spyProvider) ValidateConfig(config map[string]interface{}) error { return nil }
func (p *spyProvider) Name() string                                        { return "spy" }
func (p *spyProvider) SupportedModels() []string                           { return []string{"spy-model"} }

func TestAgentPool_PassesResponseSchemaToProvider(t *testing.T) {
    spy := &spyProvider{
        receivedRequests: []providers.CompletionRequest{},
        response: &providers.CompletionResponse{
            Text:         "test",
            Model:        "spy-model",
            TokensUsed:   10,
            FinishReason: "stop",
            StructuredData: map[string]interface{}{
                "conclusion": "test conclusion",
                "confidence": 0.9,
                "reasoning":  []interface{}{"reason 1"},
            },
        },
    }

    factory := &mockProviderFactory{providers: map[string]providers.Provider{"spy": spy}}

    schema := &providers.ResponseSchema{
        Type:     "object",
        Required: []string{"conclusion", "confidence"},
        Properties: map[string]providers.SchemaProperty{
            "conclusion": {Type: "string"},
            "confidence": {Type: "number"},
        },
    }

    agents := []AgentConfig{
        {
            Name:           "agent1",
            Provider:       "spy",
            Model:          "spy-model",
            SystemPrompt:   "Test",
            ResponseSchema: schema,
        },
    }

    pool := NewAgentPool(agents, factory, 10*time.Second)
    _, err := pool.ExecuteParallel(context.Background(), "Test topic")

    require.NoError(t, err)
    require.Len(t, spy.receivedRequests, 1)

    // Verify the provider received the ResponseSchema
    assert.NotNil(t, spy.receivedRequests[0].ResponseSchema)
    assert.Equal(t, "object", spy.receivedRequests[0].ResponseSchema.Type)
}
```

#### Test 3: End-to-End CLI Test

**檔案**: `internal/cli/commands/eval_integration_test.go` (新檔案)

**新增測試**:
```go
package commands

import (
    "bytes"
    "context"
    "os"
    "path/filepath"
    "testing"

    "github.com/spf13/viper"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "magi/pkg/providers"
)

func TestEvalCommand_EndToEnd_WithStructuredOutput(t *testing.T) {
    // Setup: Create test config
    tmpDir := t.TempDir()
    configPath := filepath.Join(tmpDir, "config.toml")

    configContent := `
[general]
version = "1.0"

[[agents]]
name = "test_agent"
provider = "openai"
model = "gpt-4"
system_prompt = "You are a test agent"
temperature = 0.7

[consensus]
strategy = "structured"
threshold = 0.85

[providers]
openai_api_key = "test-key"
`
    err := os.WriteFile(configPath, []byte(configContent), 0644)
    require.NoError(t, err)

    // Setup: Mock provider with request verification
    receivedSchema := false
    mockProvider := &testProvider{
        completeFn: func(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
            if req.ResponseSchema != nil {
                receivedSchema = true
            }
            return &providers.CompletionResponse{
                Text:       "Test conclusion",
                Model:      "gpt-4",
                TokensUsed: 100,
                StructuredData: map[string]interface{}{
                    "conclusion": "Test conclusion",
                    "confidence": 0.9,
                    "reasoning":  []interface{}{"reason 1"},
                },
            }, nil
        },
    }

    // Register mock provider (requires provider injection mechanism)
    // ... provider injection code ...

    // Execute command
    cmd := NewRootCmd()
    var stdout bytes.Buffer
    var stderr bytes.Buffer
    cmd.SetOut(&stdout)
    cmd.SetErr(&stderr)
    cmd.SetArgs([]string{
        "eval",
        "Test topic",
        "--config", configPath,
    })

    err = cmd.Execute()

    // Verify
    require.NoError(t, err)
    assert.True(t, receivedSchema, "Provider did not receive ResponseSchema")

    // Verify logs went to stderr
    assert.Contains(t, stderr.String(), "Starting evaluation")

    // Verify result went to stdout
    output := stdout.String()
    assert.Contains(t, output, "Consensus Result")
    assert.NotContains(t, output, "INFO")  // Logs should not be in stdout
}
```

#### Test 4: Negative Test for Missing Structured Data

**檔案**: `pkg/consensus/structured_test.go`

**新增測試**:
```go
func TestStructuredConsensusEngine_MissingStructuredData_ReturnsError(t *testing.T) {
    engine := NewStructuredConsensusEngine(0.8)

    // Responses without structured data
    responses := []core.AgentResponse{
        {
            AgentName:      "agent1",
            ResponseText:   "Plain text response",
            StructuredData: nil,  // Missing
        },
    }

    result, err := engine.DetectConsensus(context.Background(), responses)

    assert.Error(t, err)
    assert.Nil(t, result)
    assert.Contains(t, err.Error(), "missing structured data")
}
```

---

## 流程改善建議

### 1. 建立 Contract-First Development 流程

**問題**: ResponseSchema 應該在哪個環節定義?誰負責傳遞?

**建議**:
- 在 `pkg/providers/schemas.go` 中定義標準 schema 常數
- 在 orchestrator 層級(而非 CLI 層級)決定使用哪個 schema
- CLI 只負責讀取 config,不負責構造複雜結構

**實作**:
```go
// pkg/providers/schemas.go
package providers

var StructuredConsensusSchema = &ResponseSchema{
    Type:     "object",
    Required: []string{"conclusion", "confidence", "reasoning"},
    Properties: map[string]SchemaProperty{
        "conclusion": {Type: "string", Description: "Final conclusion"},
        "confidence": {Type: "number", Description: "Confidence 0.0-1.0"},
        "reasoning":  {Type: "array", Description: "Key reasoning points"},
        "concerns":   {Type: "array", Description: "Concerns or caveats"},
        "alternatives": {Type: "array", Description: "Alternative viewpoints"},
    },
}
```

然後在 orchestrator 或 agent pool 中自動附加:
```go
// pkg/core/pool.go
func (p *AgentPool) ExecuteParallel(...) {
    // If consensus detection is needed and no schema is set, use default
    if agent.ResponseSchema == nil {
        req.ResponseSchema = providers.StructuredConsensusSchema
    }
}
```

---

### 2. 新增 Integration Test Gate

**問題**: Unit test 和 integration test 的 mock 層次不同,導致盲點

**建議**:
- 為每個 milestone 新增一個 end-to-end integration test
- 使用 spy/stub pattern 而非 pure mock,驗證呼叫契約
- CI 中強制執行 integration test,不能只跑 unit test

**實作**:
```makefile
# Makefile
.PHONY: test-unit test-integration test-e2e test-all

test-unit:
	go test -short ./...

test-integration:
	go test -run Integration ./...

test-e2e:
	go test -run E2E ./...

test-all: test-unit test-integration test-e2e

ci: test-all
	@echo "All tests passed"
```

---

### 3. 加入 Request/Response Logging (Development Mode)

**問題**: 難以追蹤資料在呼叫鏈中如何變化

**建議**:
- 在 development mode 下,log 每個關鍵環節的 request/response
- 特別是 provider 收到的 CompletionRequest 和返回的 CompletionResponse

**實作**:
```go
// pkg/core/pool.go
func (p *AgentPool) ExecuteParallel(...) {
    // ...
    req := providers.CompletionRequest{...}

    if os.Getenv("MAGI_DEBUG") == "true" {
        logger.Debug("Sending completion request",
            zap.String("agent", agent.Name),
            zap.Bool("has_schema", req.ResponseSchema != nil),
            zap.Any("schema", req.ResponseSchema),
        )
    }

    resp, err := provider.Complete(ctx, req)

    if os.Getenv("MAGI_DEBUG") == "true" {
        logger.Debug("Received completion response",
            zap.String("agent", agent.Name),
            zap.Bool("has_structured_data", resp.StructuredData != nil),
        )
    }
}
```

---

### 4. 使用 Interface Segregation 避免 Import Cycles

**問題**: `core.AgentConfig` 依賴 `providers.ResponseSchema`,但 core 不應該依賴 providers

**建議**:
- 將 `ResponseSchema` 移到獨立的 `pkg/schema` 或保持在 `providers` 但透過 interface 引用
- 或者在 `core` 中定義 schema interface,providers 實作它

**暫不實作**: 這個問題在目前規模下影響不大,但隨著專案成長應該重構

---

## 下一步

### 階段二執行順序 (TDD)

1. **Test 1: Contract Test** (eval_test.go) - 驗證 buildEvaluationRequest 的輸出
2. **Fix 1: 修改 AgentConfig 和 buildEvaluationRequest** - 讓測試通過
3. **Test 2: Integration Test** (pool_test.go) - 驗證 pool 傳遞 schema 給 provider
4. **Fix 1.1: 修改 pool.go** - 傳遞 ResponseSchema
5. **Test 3: Logger stderr Test** - 驗證 logger 輸出到 stderr
6. **Fix 2: 修改 initLogger** - 重定向到 stderr
7. **執行所有測試** - 確保沒有 regression
8. **Test 4: Negative Test** (structured_test.go) - 驗證錯誤處理
9. **手動測試** - 執行 `magi eval` 驗證完整流程

---

## 總結

此次問題的核心在於資料傳遞的斷鏈:

1. ResponseSchema 定義在 providers 層,但在 CLI → core → pool 的傳遞鏈中遺失
2. 測試使用 mock 繞過了真實的資料流,沒有捕捉到這個問題
3. Graceful degradation 設計隱藏了錯誤(應該要明確告知使用者)

修復方案遵循 Contract-First + TDD 原則:
- 先寫測試定義期望行為
- 再修改程式碼滿足測試
- 最後執行完整測試套件確保沒有 regression

這個問題也凸顯了 end-to-end integration test 的重要性,以及 spy/stub pattern 在驗證呼叫契約時的價值。
