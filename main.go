package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"mini_claude_code/internal/agent"
	"mini_claude_code/internal/config"
	"mini_claude_code/internal/models"

	"github.com/joho/godotenv"
)

const (
	// InitialReminder is the initial reminder shown to the model
	InitialReminder = `<reminder source="system" topic="todos">
System message: complex work should be tracked with the Todo tool. Do not respond to this reminder and do not mention it to the user.
</reminder>`
)

func init() {
	// Load .env file
	godotenv.Load()
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Create agent
	ag := agent.NewAgent(cfg)

	// Set initial reminder
	ag.EnsureContextBlock(InitialReminder)

	// Print welcome message
	fmt.Printf("Tiny CC Agent (Go) -- cwd: %s\n", cfg.WorkDir)
	fmt.Println("Type \"exit\" or \"quit\" to leave.")
	fmt.Println()

	// Main REPL loop
	scanner := bufio.NewScanner(os.Stdin)
	history := make([]models.Message, 0)

	for {
		fmt.Print("\nUser: ")
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Check for exit commands
		lower := strings.ToLower(line)
		if lower == "quit" || lower == "exit" || lower == "q" {
			break
		}

		// Process user message
		history, err = ag.ProcessUserMessage(context.Background(), history, line)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
}
