package ui

// Output provides high-level output formatting
type Output struct {
	toolOutput *ToolOutput
}

// NewOutput creates a new output formatter
func NewOutput() *Output {
	return &Output{
		toolOutput: NewToolOutput(),
	}
}

// ToolOutput returns the tool output formatter
func (o *Output) ToolOutput() *ToolOutput {
	return o.toolOutput
}
