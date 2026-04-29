package main

import (
    "bufio"
    "encoding/json"
    "fmt"
    "os"
    "strings"
)

type Agent struct {
    client    *LMStudioClient  // Connection to the AI
    tools     map[string]Tool  // Available tools
    messages  []Message        // Conversation history
    maxTurns  int             // Safety limit
}

func NewAgent(client *LMStudioClient) *Agent {
    tools := make(map[string]Tool)

    // Register all available tools
    toolList := []Tool{
        ReadFileTool{},
        ListFilesTool{},
        EditFileTool{},
        CreateFileTool{},
    }

    for _, tool := range toolList {
        tools[tool.Name()] = tool
    }

    return &Agent{
        client:   client,
        tools:    tools,
        messages: []Message{},
        maxTurns: 10, // Prevent infinite loops
    }
}

func (a *Agent) processWithAI() error {
    turns := 0

    for turns < a.maxTurns {
        turns++

        // Ask the AI what to do
        response, err := a.client.CreateChatCompletion(a.messages, a.getToolSchemas())
        if err != nil {
            return fmt.Errorf("failed to get AI response: %w", err)
        }

        assistantMessage := response.Choices[0].Message

        // Did the AI want to use tools?
        if len(assistantMessage.ToolCalls) > 0 {
            fmt.Println("\n🔧 Using tools...")

            // Remember what the AI said
            a.messages = append(a.messages, assistantMessage)

            // Execute each requested tool
            for _, toolCall := range assistantMessage.ToolCalls {
                result := a.executeToolCall(toolCall)

                // Save the result for the AI to see
                a.messages = append(a.messages, Message{
                    Role:       "tool",
                    Content:    result,
                    ToolCallID: toolCall.ID,
                })

                fmt.Printf("   ✓ %s executed\n", toolCall.Function.Name)
                if result != "" && !strings.HasPrefix(result, "Error:") {
                    fmt.Printf("   Result: %s\n", result)
                }
            }

            // Loop again so the AI can use the tool results
            continue
        }

        // AI gave a final answer
        if assistantMessage.Content != "" {
            fmt.Printf("\n🤖 Agent: %s\n", assistantMessage.Content)
            a.messages = append(a.messages, assistantMessage)
        }

        break
    }

    return nil
}

func (a *Agent) executeToolCall(toolCall ToolCall) string {
    tool, exists := a.tools[toolCall.Function.Name]
    if !exists {
        availableTools := make([]string, 0, len(a.tools))
        for name := range a.tools {
            availableTools = append(availableTools, name)
        }
        return fmt.Sprintf("Error: Unknown tool '%s'. Available: %v",
            toolCall.Function.Name, availableTools)
    }

    result, err := tool.Execute(json.RawMessage(toolCall.Function.Arguments))
    if err != nil {
        return fmt.Sprintf("Error executing %s: %v", toolCall.Function.Name, err)
    }

    return result
}