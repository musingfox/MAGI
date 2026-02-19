package output

import (
	"encoding/json"
	"magi/pkg/core"
)

// JSONFormatter formats evaluation results as JSON
type JSONFormatter struct {
	pretty bool
}

// NewJSONFormatter creates a new JSON formatter
func NewJSONFormatter(pretty bool) *JSONFormatter {
	return &JSONFormatter{pretty: pretty}
}

// Format formats the evaluation result as JSON
func (f *JSONFormatter) Format(result *core.EvaluationResult) (string, error) {
	var data []byte
	var err error

	if f.pretty {
		data, err = json.MarshalIndent(result, "", "  ")
	} else {
		data, err = json.Marshal(result)
	}

	if err != nil {
		return "", err
	}

	return string(data), nil
}
