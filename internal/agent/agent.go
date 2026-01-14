package agent

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"mini_claude_code/internal/api"
	"mini_claude_code/internal/config"
	"mini_claude_code/internal/models"
	"mini_claude_code/internal/tools"
	"mini_claude_code/internal/ui"
)

const (
	// MaxAgentIterations is the maximum number of agent loop iterations
	MaxAgentIterations = 10
)

// SystemPromptTemplate is the template for the system prompt
const SystemPromptTemplate = "You are a coding agent operating INSIDE the user's repository at %s.\n" +
	"Follow this loop strictly: plan briefly → use TOOLS to act directly on files/shell → report concise results.\n" +
	"Rules:\n" +
	"- Prefer taking actions with tools (read/write/edit/bash) over long prose.\n" +
	"- Keep outputs terse. Use bullet lists / checklists when summarizing.\n" +
	"- Never invent file paths. Ask via reads or list directories first if unsure.\n" +
	"- For edits, apply the smallest change that satisfies the request.\n" +
	"- For bash, avoid destructive or privileged commands; stay inside the workspace.\n" +
	"- Use the TodoWrite tool to maintain multi-step plans when needed.\n" +
	"- After finishing, summarize what changed and how to run or test."

// Agent represents the AI coding agent
type Agent struct {
	config       *config.Config
	apiClient    *api.Client
	toolRegistry *tools.Registry
	todoManager  *tools.TodoManager
	ui           *ui.Output
	state        *AgentState
}

// AgentState holds the agent's runtime state
type AgentState struct {
	RoundsWithoutTodo int
	mu                sync.Mutex
	pendingBlocks     []models.ContentBlock
}

// NewAgent creates a new agent
func NewAgent(cfg *config.Config) *Agent {
	todoMgr := &tools.TodoManager{}
	return &Agent{
		config:       cfg,
		apiClient:    api.NewClient(cfg),
		toolRegistry: tools.NewRegistry(todoMgr),
		todoManager:  todoMgr,
		ui:           ui.NewOutput(),
		state: &AgentState{
			RoundsWithoutTodo: 0,
			pendingBlocks:     make([]models.ContentBlock, 0),
		},
	}
}

// SetTodoManager sets a custom todo manager (for testing)
func (a *Agent) SetTodoManager(tm *tools.TodoManager) {
	a.todoManager = tm
}

// GetToolRegistry returns the tool registry
func (a *Agent) GetToolRegistry() *tools.Registry {
	return a.toolRegistry
}

// ProcessUserMessage handles a user message and returns the updated history
func (a *Agent) ProcessUserMessage(ctx context.Context, history []models.Message, userText string) ([]models.Message, error) {
	// Inject reminders into user content
	content := a.injectReminders(userText)
	userMsg := models.Message{
		Role:    "user",
		Content: content,
	}
	history = append(history, userMsg)

	// Run agent loop
	updated, err := a.runLoop(ctx, history)
	if err != nil {
		return history, err
	}

	return append(history, updated...), nil
}

// runLoop executes the main agent loop
func (a *Agent) runLoop(ctx context.Context, history []models.Message) ([]models.Message, error) {
	messages := a.buildMessages(history)
	toolDefs := a.toolRegistry.Definitions()

	for i := 0; i < MaxAgentIterations; i++ {
		// Show waiting spinner
		spin := ui.NewSpinner("Waiting for model")
		spin.Start()
		resp, err := a.apiClient.Send(ctx, messages, toolDefs)
		spin.Stop()

		if err != nil {
			return nil, fmt.Errorf("api error: %w", err)
		}

		if len(resp.Choices) == 0 {
			return nil, errors.New("no choices found")
		}

		choice := resp.Choices[0]
		assistantMsg := choice.Message

		// Print text content
		if content, ok := assistantMsg.Content.(string); ok && content != "" {
			fmt.Println(content)
		}

		// Add to histories
		messages = append(messages, assistantMsg)
		history = append(history, assistantMsg)

		// Check for tool calls
		if choice.FinishReason == "tool_calls" && len(assistantMsg.ToolCalls) > 0 {
			history, err = a.executeToolCalls(history, assistantMsg.ToolCalls)
			if err != nil {
				return nil, err
			}
			messages = a.buildMessages(history)
			continue
		}

		// Normal completion
		break
	}

	return history, nil
}

// executeToolCalls executes all tool calls and returns updated history
func (a *Agent) executeToolCalls(history []models.Message, toolCalls []models.ToolCall) ([]models.Message, error) {
	output := ui.NewToolOutput()

	for _, tc := range toolCalls {
		output.Tool(tc.Function.Name, tc.Function.Arguments)

		resultMsg := tools.ExecuteToolCall(a.toolRegistry, a.config, tc)
		output.Result(clampText(resultMsg.Content.(string), 2000))

		history = append(history, resultMsg)
	}

	return history, nil
}

// buildMessages constructs the message slice with system prompt
func (a *Agent) buildMessages(history []models.Message) []models.Message {
	sysPrompt := fmt.Sprintf(SystemPromptTemplate, a.config.WorkDir)
	messages := make([]models.Message, 0, len(history)+1)
	messages = append(messages, models.Message{
		Role:    "system",
		Content: sysPrompt,
	})
	messages = append(messages, history...)
	return messages
}

// injectReminders adds pending context blocks to user input
func (a *Agent) injectReminders(userText string) interface{} {
	a.state.mu.Lock()
	defer a.state.mu.Unlock()

	if len(a.state.pendingBlocks) == 0 {
		return userText
	}

	blocks := make([]models.ContentBlock, len(a.state.pendingBlocks))
	copy(blocks, a.state.pendingBlocks)
	blocks = append(blocks, models.ContentBlock{
		Type: "text",
		Text: userText,
	})
	a.state.pendingBlocks = nil
	return blocks
}

// EnsureContextBlock adds a context block reminder
func (a *Agent) EnsureContextBlock(text string) {
	a.state.mu.Lock()
	defer a.state.mu.Unlock()

	for _, block := range a.state.pendingBlocks {
		if block.Text == text {
			return
		}
	}
	a.state.pendingBlocks = append(a.state.pendingBlocks, models.ContentBlock{
		Type: "text",
		Text: text,
	})
}

// GetTodoView returns the current todo list view
func (a *Agent) GetTodoView() string {
	return a.todoManager.Render()
}

func clampText(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	if len([]rune(s)) <= limit {
		return s
	}
	runes := []rune(s)
	truncated := string(runes[:limit])
	extras := len(runes) - limit
	return fmt.Sprintf("%s\n\n...<truncated %d chars>", truncated, extras)
}
