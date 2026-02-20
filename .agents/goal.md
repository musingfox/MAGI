# Goal: MAGI Core Enhancement (M3.5)

在進入 Web API (M4) 之前，先強化 MAGI 的核心功能。專注於以下三個方向：

## 1. Agent 溝通可觀測性 (Observability)

讓 agent 們彼此的溝通過程可以被觀察和追蹤，包含：
- 每個 agent 的回應內容
- 推理過程 (reasoning)
- 投票理由
- 時間軸 (timeline) 資訊

## 2. Divergent 狀態接續討論

當共識引擎偵測到 divergent（分歧）狀態時：
- 不是直接結束討論
- 可以接續進行更深入的討論輪次
- 嘗試收斂意見
- 設定合理的討論輪次上限

## 3. 提供更多資訊給 Agents

在討論過程中，為 agent 們提供更豐富的上下文資訊：
- 其他 agent 的論點摘要
- 分歧點分析
- 歷史討論內容
- 幫助 agents 做出更有品質的討論

## Context

- Project: MAGI Multi-Agent Consensus Evaluation System
- Language: Go 1.22+
- Current State: M1 (Core), M2 (Consensus & Discussion), M3 (CLI) completed
- Test Coverage: 137+ tests passing, 85.8% coverage
- Next Milestone: M4 (Web API)

## Constraints

- All existing 137+ tests must continue to pass
- Follow Contract-First and SDD principles
- Code and documentation in English
- Maintain backward compatibility with existing CLI
