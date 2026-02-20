package output

import (
	"fmt"
	"magi/pkg/core"
)

// Formatter defines the interface for formatting evaluation results
type Formatter interface {
	Format(result *core.EvaluationResult) (string, error)
}

// NewFormatter creates a formatter based on the format type
func NewFormatter(format string, colorize bool, detail bool) (Formatter, error) {
	switch format {
	case "text":
		return NewTextFormatter(colorize, detail), nil
	case "json":
		return NewJSONFormatter(true), nil // Always pretty-print JSON
	case "markdown":
		return NewMarkdownFormatter(detail), nil
	default:
		return nil, fmt.Errorf("unsupported format: %s (supported: text, json, markdown)", format)
	}
}
