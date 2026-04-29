package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

// LMStudioClient handles all communication with our local AI
type LMStudioClient struct {
    baseURL string // Where LM Studio lives (http://127.0.0.1:1234)
    model   string // Which model to use
}

func NewLMStudioClient(baseURL, model string) *LMStudioClient {
    return &LMStudioClient{
        baseURL: baseURL,
        model:   model,
    }
}

type Message struct {
    Role       string     `json:"role"`        // Who's talking: "user", "assistant", or "tool"
    Content    string     `json:"content"`     // What they're saying
    ToolCalls  []ToolCall `json:"tool_calls,omitempty"`  // Tools the AI wants to use
    ToolCallID string     `json:"tool_call_id,omitempty"` // Links responses back to requests
}

func (c *LMStudioClient) CreateChatCompletion(messages []Message, tools []ToolSchema) (*ChatResponse, error) {
    // Package up our request
    request := ChatRequest{
        Model:       c.model,        // Which AI to use
        Messages:    messages,       // The conversation so far
        Tools:       tools,          // Available tools
        MaxTokens:   1000,           // Response length limit
        Temperature: 0.7,            // Creativity level (0=boring, 1=creative)
    }

    // Tell the AI it can use tools when needed
    if len(tools) > 0 {
        request.ToolChoice = "auto"
    }

    // Convert to JSON and send
    jsonData, err := json.Marshal(request)
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }

    resp, err := http.Post(
        c.baseURL+"/v1/chat/completions",
        "application/json",
        bytes.NewBuffer(jsonData),
    )
    if err != nil {
        return nil, fmt.Errorf("failed to send request: %w", err)
    }
    defer resp.Body.Close()

    // Parse the response
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read response: %w", err)
    }

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
    }

    var chatResp ChatResponse
    if err := json.Unmarshal(body, &chatResp); err != nil {
        return nil, fmt.Errorf("failed to parse response: %w", err)
    }

    return &chatResp, nil
}