package ui

// Output provides high-level output formatting
type Output struct {
	toolOutput   *ToolOutput
	streamOutput *StreamOutput
}

// NewOutput creates a new output formatter
func NewOutput(eventChan <-chan OutputEvent) *Output {
	streamOutput := NewStreamOutput(eventChan)
	streamOutput.Start()
	return &Output{
		toolOutput:   NewToolOutput(),
		streamOutput: streamOutput,
	}
}

// ToolOutput returns the tool output formatter
func (o *Output) ToolOutput() *ToolOutput {
	return o.toolOutput
}
