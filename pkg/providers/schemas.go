package providers

// StructuredConsensusSchema is the standard response schema for structured consensus detection.
// When agents use this schema, the consensus engine can extract conclusion, confidence,
// and reasoning to determine agreement.
//
// All properties are required because OpenAI strict mode mandates it.
var StructuredConsensusSchema = &ResponseSchema{
	Type:     "object",
	Required: []string{"conclusion", "confidence", "reasoning", "concerns", "alternatives"},
	Properties: map[string]SchemaProperty{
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
			Description: "List of key reasoning points supporting the conclusion",
			Items:       &SchemaProperty{Type: "string"},
		},
		"concerns": {
			Type:        "array",
			Description: "List of concerns or caveats about the conclusion",
			Items:       &SchemaProperty{Type: "string"},
		},
		"alternatives": {
			Type:        "array",
			Description: "Alternative viewpoints or approaches considered",
			Items:       &SchemaProperty{Type: "string"},
		},
	},
}
