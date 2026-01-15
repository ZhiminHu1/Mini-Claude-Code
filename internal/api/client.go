package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mini_claude_code/internal/ui"
	"net/http"
	"os"
	"strings"
	"time"

	"mini_claude_code/internal/config"
	"mini_claude_code/internal/models"
)

// Client handles communication with the chat API
type Client struct {
	config     *config.Config
	httpClient *http.Client
	data       chan<- ui.OutputEvent
}

// NewClient creates a new API client
func NewClient(cfg *config.Config, data chan<- ui.OutputEvent) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		data: data,
	}
}

// ChatRequest represents a request to the chat API
type ChatRequest struct {
	Model     string                   `json:"model"`
	Messages  []models.Message         `json:"messages"`
	Tools     []map[string]interface{} `json:"tools"`
	MaxTokens int                      `json:"max_tokens"`
	Stream    bool                     `json:"stream"`
	Thinking  *ThinkingConfig          `json:"thinking,omitempty"`
}

// ThinkingConfig represents the thinking configuration for compatible APIs
type ThinkingConfig struct {
	Type          string `json:"type"`
	ClearThinking bool   `json:"clear_thinking"`
}

// Send sends a chat request and returns the response
func (c *Client) Send(ctx context.Context, messages []models.Message, tools []map[string]interface{}) (*models.APIResponse, error) {
	// Build request body
	body := c.buildRequest(messages, tools)

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	// Debug logging
	if c.config.Debug {
		fmt.Fprintf(os.Stderr, "\n[DEBUG] Request URL :: %s\n", c.config.APIEndpoint())
		fmt.Fprintf(os.Stderr, "[DEBUG] Payload :: %s\n", string(payload))
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", c.config.APIEndpoint(), bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	// Handle response based on stream mode
	if c.config.Stream {
		return c.handleStreamingResponse(resp)
	}
	return c.handleNonStreamingResponse(resp)
}

// buildRequest constructs the chat request body
func (c *Client) buildRequest(messages []models.Message, tools []map[string]interface{}) ChatRequest {
	body := ChatRequest{
		Model:     c.config.Model,
		Messages:  messages,
		Tools:     tools,
		MaxTokens: c.config.MaxTokens,
		Stream:    c.config.Stream,
	}

	// Add thinking configuration for compatible APIs (like GLM)
	if !c.config.Thinking {
		body.Thinking = &ThinkingConfig{
			Type:          "disabled",
			ClearThinking: true,
		}
	}

	return body
}

// handleNonStreamingResponse handles non-streaming API responses
func (c *Client) handleNonStreamingResponse(resp *http.Response) (*models.APIResponse, error) {
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if c.config.Debug {
		fmt.Fprintf(os.Stderr, "[DEBUG] Response :: %s\n", string(data))
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("api error: status %d, body: %s", resp.StatusCode, clampForLog(string(data)))
	}

	var result models.APIResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	content, ok := result.Choices[0].Message.Content.(string)
	if !ok {
		content = ""
	}
	c.data <- ui.OutputEvent{
		Type: ui.OutputTypeContent,
		Data: content,
	}

	return &result, nil
}

// handleStreamingResponse handles streaming API responses
func (c *Client) handleStreamingResponse(resp *http.Response) (*models.APIResponse, error) {
	if resp.StatusCode >= 400 {
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("read error response: %w", err)
		}
		return nil, fmt.Errorf("api error: status %d, body: %s", resp.StatusCode, string(data))
	}

	var accumulatedToolCalls []models.ToolCall
	var finishReason string

	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		line := scanner.Text()

		// Skip empty lines and SSE non-data lines
		if strings.TrimSpace(line) == "" || !strings.HasPrefix(line, "data: ") {
			continue
		}
		if c.config.Debug {
			fmt.Printf("[DEBUG] Raw Line Data: %s\n", line)
		}

		// Extract JSON data
		dataStr := strings.TrimPrefix(line, "data: ")
		if dataStr == "[DONE]" {
			break
		}

		// Parse chunk
		var chunk StreamChunk
		if err := json.Unmarshal([]byte(dataStr), &chunk); err != nil {
			if c.config.Debug {
				fmt.Fprintf(os.Stderr, "[DEBUG] Failed to parse chunk: %v\n", err)
			}
			continue
		}

		// Process delta content
		if len(chunk.Choices) > 0 {
			choice := chunk.Choices[0]
			delta := choice.Delta

			// Handle reasoning content (思考过程)
			if delta.ReasoningContent != "" {
				c.data <- ui.OutputEvent{
					Type: ui.OutputTypeReasoning,
					Data: delta.ReasoningContent,
				}
			}

			// Handle text content
			if delta.Content != "" {
				c.data <- ui.OutputEvent{
					Type: ui.OutputTypeContent,
					Data: delta.Content,
				}
			}

			// Handle tool calls (accumulate for streaming)
			if len(delta.ToolCalls) > 0 {
				if accumulatedToolCalls == nil {
					accumulatedToolCalls = make([]models.ToolCall, 0)
				}
				accumulatedToolCalls = append(accumulatedToolCalls, delta.ToolCalls...)
			}

			// Check if finished
			if choice.FinishReason != "" {
				finishReason = choice.FinishReason
				break
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read stream: %w", err)
	}

	// Build response from accumulated data
	response := &models.APIResponse{
		Choices: []models.Choice{
			{
				Message: models.Message{
					Role: "assistant",
					// 消息打印交给其他函数处理
					Content:   "",
					ToolCalls: accumulatedToolCalls,
				},
				FinishReason: finishReason,
			},
		},
	}

	return response, nil
}

// StreamChunk represents a streaming response chunk
type StreamChunk struct {
	ID      string        `json:"id"`
	Object  string        `json:"object"`
	Created int64         `json:"created"`
	Model   string        `json:"model"`
	Choices []ChoiceChunk `json:"choices"`
}

// ChoiceChunk represents a choice in a streaming chunk
type ChoiceChunk struct {
	Index        int    `json:"index"`
	Delta        Delta  `json:"delta"`
	FinishReason string `json:"finish_reason"`
}

// Delta represents the incremental content in streaming
type Delta struct {
	Role             string            `json:"role,omitempty"`
	Content          string            `json:"content,omitempty"`
	ReasoningContent string            `json:"reasoning_content,omitempty"` // 思考过程内容
	ToolCalls        []models.ToolCall `json:"tool_calls,omitempty"`
}

func clampForLog(s string) string {
	const maxLogLength = 2000
	if len([]rune(s)) <= maxLogLength {
		return s
	}
	runes := []rune(s)
	truncated := string(runes[:maxLogLength])
	extras := len(runes) - maxLogLength
	return fmt.Sprintf("%s\n\n...<truncated %d chars>", truncated, extras)
}
