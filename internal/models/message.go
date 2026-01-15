package models

// Message represents a chat message in the conversation
type Message struct {
	Role       string      `json:"role"`              // system, user, assistant, tool
	Content    interface{} `json:"content,omitempty"` // string or []ContentBlock
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string      `json:"tool_call_id,omitempty"`
	Name       string      `json:"name,omitempty"`
}

// ToolCall represents a tool call requested by the model
type ToolCall struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

// Function represents a function call within a tool call
type Function struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON string
}

// ContentBlock represents a block of content for multi-modal messages
type ContentBlock struct {
	Type string `json:"type"` // "text"
	Text string `json:"text"`
}

// APIResponse represents the response from the chat API
type APIResponse struct {
	ID        string   `json:"id"`
	RequestID string   `json:"request_id"`
	Model     string   `json:"model"`
	Choices   []Choice `json:"choices"`
}

// Choice represents a choice in the API response
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// StreamChunk represents a chunk of streaming response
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
	Role             string     `json:"role,omitempty"`
	Content          string     `json:"content,omitempty"`
	ReasoningContent string     `json:"reasoning_content,omitempty"` // 思考过程内容
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
}
