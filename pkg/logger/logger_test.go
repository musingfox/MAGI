package logger

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestNewLogger(t *testing.T) {
	t.Run("create development logger", func(t *testing.T) {
		logger, err := New(Config{
			Level:       "info",
			Development: true,
		})
		require.NoError(t, err)
		assert.NotNil(t, logger)
	})

	t.Run("create production logger", func(t *testing.T) {
		logger, err := New(Config{
			Level:       "info",
			Development: false,
		})
		require.NoError(t, err)
		assert.NotNil(t, logger)
	})

	t.Run("invalid log level", func(t *testing.T) {
		logger, err := New(Config{
			Level: "invalid",
		})
		assert.Error(t, err)
		assert.Nil(t, logger)
	})
}

func TestLogLevels(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		expected zapcore.Level
	}{
		{"debug level", "debug", zapcore.DebugLevel},
		{"info level", "info", zapcore.InfoLevel},
		{"warn level", "warn", zapcore.WarnLevel},
		{"error level", "error", zapcore.ErrorLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger, err := New(Config{
				Level:       tt.level,
				Development: false,
				Output:      &buf,
			})
			require.NoError(t, err)
			assert.NotNil(t, logger)

			// Test that logger accepts the level
			logger.Debug("debug message")
			logger.Info("info message")
			logger.Warn("warn message")
			logger.Error("error message")
		})
	}
}

func TestStructuredLogging(t *testing.T) {
	t.Run("log with fields", func(t *testing.T) {
		var buf bytes.Buffer
		logger, err := New(Config{
			Level:       "info",
			Development: false,
			Output:      &buf,
		})
		require.NoError(t, err)

		logger.Info("test message",
			zap.String("evaluation_id", "eval-123"),
			zap.String("agent_name", "test_agent"),
			zap.Int("tokens", 100),
		)

		// Parse JSON output
		var logEntry map[string]interface{}
		err = json.Unmarshal(buf.Bytes(), &logEntry)
		require.NoError(t, err)

		assert.Equal(t, "test message", logEntry["msg"])
		assert.Equal(t, "eval-123", logEntry["evaluation_id"])
		assert.Equal(t, "test_agent", logEntry["agent_name"])
		assert.Equal(t, float64(100), logEntry["tokens"])
	})
}

func TestWith(t *testing.T) {
	t.Run("create child logger with fields", func(t *testing.T) {
		var buf bytes.Buffer
		logger, err := New(Config{
			Level:       "info",
			Development: false,
			Output:      &buf,
		})
		require.NoError(t, err)

		childLogger := logger.With(
			zap.String("evaluation_id", "eval-456"),
		)

		childLogger.Info("child message")

		var logEntry map[string]interface{}
		err = json.Unmarshal(buf.Bytes(), &logEntry)
		require.NoError(t, err)

		assert.Equal(t, "child message", logEntry["msg"])
		assert.Equal(t, "eval-456", logEntry["evaluation_id"])
	})
}

func TestGlobalLogger(t *testing.T) {
	t.Run("init and use global logger", func(t *testing.T) {
		var buf bytes.Buffer
		err := Init(Config{
			Level:       "info",
			Development: false,
			Output:      &buf,
		})
		require.NoError(t, err)

		Info("global info message",
			zap.String("key", "value"),
		)

		var logEntry map[string]interface{}
		err = json.Unmarshal(buf.Bytes(), &logEntry)
		require.NoError(t, err)

		assert.Equal(t, "global info message", logEntry["msg"])
		assert.Equal(t, "value", logEntry["key"])
	})

	t.Run("global logger functions", func(t *testing.T) {
		var buf bytes.Buffer
		err := Init(Config{
			Level:       "debug",
			Development: false,
			Output:      &buf,
		})
		require.NoError(t, err)

		Debug("debug msg")
		Info("info msg")
		Warn("warn msg")
		Error("error msg")

		// Should have 4 log entries
		lines := bytes.Split(buf.Bytes(), []byte("\n"))
		// Filter empty lines
		count := 0
		for _, line := range lines {
			if len(line) > 0 {
				count++
			}
		}
		assert.Equal(t, 4, count)
	})
}

func TestSync(t *testing.T) {
	t.Run("sync logger", func(t *testing.T) {
		var buf bytes.Buffer
		logger, err := New(Config{
			Level:       "info",
			Development: false,
			Output:      &buf,
		})
		require.NoError(t, err)

		// Should not panic (may return error on stdout/stderr sync, which is expected)
		_ = logger.Sync()
	})
}

func TestDevelopmentVsProduction(t *testing.T) {
	t.Run("development mode output", func(t *testing.T) {
		var buf bytes.Buffer
		logger, err := New(Config{
			Level:       "info",
			Development: true,
			Output:      &buf,
		})
		require.NoError(t, err)

		logger.Info("dev message")

		// Development mode uses console encoder (not JSON)
		output := buf.String()
		assert.Contains(t, output, "dev message")
	})

	t.Run("production mode output", func(t *testing.T) {
		var buf bytes.Buffer
		logger, err := New(Config{
			Level:       "info",
			Development: false,
			Output:      &buf,
		})
		require.NoError(t, err)

		logger.Info("prod message")

		// Production mode uses JSON encoder
		var logEntry map[string]interface{}
		err = json.Unmarshal(buf.Bytes(), &logEntry)
		require.NoError(t, err)
		assert.Equal(t, "prod message", logEntry["msg"])
	})
}
