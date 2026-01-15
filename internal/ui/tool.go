package ui

import "fmt"

// ToolOutput formats tool execution output
type ToolOutput struct{}

// NewToolOutput creates a new tool output formatter
func NewToolOutput() *ToolOutput {
	return &ToolOutput{}
}

// Tool prints a tool invocation
func (t *ToolOutput) Tool(kind, title string) {
	if title == "" {
		fmt.Printf("\n[tool] %s\n", kind)
		return
	}
	fmt.Printf("\n[tool] %s(%s)\n", kind, title)
}

// Result prints a tool result
func (t *ToolOutput) Result(text string) {
	t.printIndented("->", text)
}

// Error prints a tool error
func (t *ToolOutput) Error(text string) {
	t.printIndented("!", text)
}

// printIndented prints text with an indentation prefix
func (t *ToolOutput) printIndented(prefix, text string) {
	fmt.Printf("  <%s> %s\n", prefix, text)
}
