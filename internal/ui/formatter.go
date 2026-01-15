package ui

import "fmt"

// ANSI color codes for terminal output
const (
	Reset = "\033[0m"
	White = "\033[37m%s"
	Gray  = "\033[90m%s"
)

// Formatter handles terminal output formatting.
type Formatter struct {
	useColors   bool
	debugMode   bool
	lastSection OutputType
}

// NewFormatter creates a new Formatter with default settings.
func NewFormatter() *Formatter {
	return &Formatter{
		useColors: true,
		debugMode: true,
	}
}

// PrintReasoning prints reasoning content in gray.
func (f *Formatter) PrintReasoning(text string) {
	f.ensureNewline(OutputTypeReasoning)
	if f.useColors {
		fmt.Printf(Gray, text)
	} else {
		fmt.Print(text)
	}
	fmt.Print(Reset)
}

// PrintContent prints regular content in white.
func (f *Formatter) PrintContent(text string) {
	f.ensureNewline(OutputTypeContent)
	if f.useColors {
		fmt.Printf(White, text)
	} else {
		fmt.Print(text)
	}
	fmt.Print(Reset)
}

// ensureNewline prints a newline if switching to a different section.
func (f *Formatter) ensureNewline(section OutputType) {
	if f.lastSection != section {
		fmt.Print("\n")
	}
	f.lastSection = section
}
