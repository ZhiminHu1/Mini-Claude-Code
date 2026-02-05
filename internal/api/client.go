package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"mini_claude_code/internal/config"
	"mini_claude_code/internal/models"
)

// Client handles communication with the chat API
type Client struct {
	config     *config.Config
	httpClient *http.Client
}

// NewClient creates a new API client
func NewClient(cfg *config.Config) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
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

	// Debug: Log request details
	if c.config.Debug {
		debugLog("=== API Request ===")
		debugLog("URL: %s", c.config.APIEndpoint())
		debugLog("Payload: %s", formatJSON(payload))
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

	// Debug: Log response details
	if c.config.Debug {
		debugLog("=== API Response ===")
		debugLog("Status: %d", resp.StatusCode)
		debugLog("Raw Response: %s", formatJSON(data))
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("api error: status %d, body: %s", resp.StatusCode, clampForLog(string(data)))
	}

	var result models.APIResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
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

	var finalContent strings.Builder
	var accumulatedToolCalls []models.ToolCall

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()

		// Skip empty lines and SSE non-data lines
		if strings.TrimSpace(line) == "" || !strings.HasPrefix(line, "data: ") {
			continue
		}

		// Extract JSON data
		dataStr := strings.TrimPrefix(line, "data: ")
		if dataStr == "[DONE]" {
			break
		}

		// Parse chunk
		var chunk StreamChunk
		if err := json.Unmarshal([]byte(dataStr), &chunk); err != nil {
			// Debug: Log parse failures (only in debug mode)
			if c.config.Debug {
				debugLog("[WARN] Failed to parse stream chunk: %v | Raw: %s", err, dataStr)
			}
			continue
		}

		// Process delta content
		if len(chunk.Choices) > 0 {
			choice := chunk.Choices[0]
			delta := choice.Delta

			// Handle text content
			if delta.Content != "" {
				finalContent.WriteString(delta.Content)
			}

			// Handle tool calls (accumulate for streaming)
			if len(delta.ToolCalls) > 0 {
				accumulatedToolCalls = append(accumulatedToolCalls, delta.ToolCalls...)
			}

			// Check if finished
			if choice.FinishReason != "" {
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
					Role:      "assistant",
					Content:   finalContent.String(),
					ToolCalls: accumulatedToolCalls,
				},
				FinishReason: "stop",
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
	Role      string            `json:"role,omitempty"`
	Content   string            `json:"content,omitempty"`
	ToolCalls []models.ToolCall `json:"tool_calls,omitempty"`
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

// debugLog 输出调试日志到 stderr，避免污染标准输出
// DEBUG模式下输出结构化日志，便于问题排查
func debugLog(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	// 添加DEBUG前缀标识，方便过滤
	fmt.Printf("[DEBUG] %s\n", msg)
}

// formatJSON 格式化JSON字节数组为可读的缩进字符串
// 用于美化显示API请求/响应的JSON内容
func formatJSON(data []byte) string {
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		// JSON格式化失败时返回原始字符串
		return string(data)
	}
	return buf.String()
}
