package main

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strings"
)

// Every tool needs these four things
type Tool interface {
    Name() string                                    // What the AI calls it
    Description() string                             // When to use it
    Schema() ToolSchema                              // What parameters it needs
    Execute(args json.RawMessage) (string, error)   // What it actually does
}

type ReadFileTool struct{}

func (t ReadFileTool) Name() string {
    return "read_file"
}

func (t ReadFileTool) Description() string {
    return "Read the contents of a file"
}

func (t ReadFileTool) Schema() ToolSchema {
    return ToolSchema{
        Type: "function",
        Function: struct {
            Name        string                 `json:"name"`
            Description string                 `json:"description"`
            Parameters  map[string]interface{} `json:"parameters"`
        }{
            Name:        t.Name(),
            Description: t.Description(),
            Parameters: map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "path": map[string]interface{}{
                        "type":        "string",
                        "description": "The path to the file to read",
                    },
                },
                "required": []string{"path"},
            },
        },
    }
}

func (t ReadFileTool) Execute(args json.RawMessage) (string, error) {
    var params map[string]interface{}
    if err := json.Unmarshal(args, &params); err != nil {
        return "", fmt.Errorf("invalid arguments: %w", err)
    }

    // Handle different parameter names that models might use
    path := ""
    if p, ok := params["path"].(string); ok {
        path = p
    } else if p, ok := params["file"].(string); ok {
        path = p
    } else if p, ok := params["filename"].(string); ok {
        path = p
    }

    if path == "" {
        return "", fmt.Errorf("path parameter required")
    }

    content, err := os.ReadFile(path)
    if err != nil {
        return "", fmt.Errorf("failed to read file: %w", err)
    }

    return string(content), nil
}

func (t ListFilesTool) Execute(args json.RawMessage) (string, error) {
    var params map[string]interface{}
    json.Unmarshal(args, &params)

    // Handle parameter variations
    path := ""
    if p, ok := params["path"].(string); ok {
        path = p
    } else if p, ok := params["dir"].(string); ok {
        path = p
    } else if p, ok := params["directory"].(string); ok {
        path = p
    }

    // Default to current directory
    if path == "" || path == "current directory" || path == "." {
        path = "."
    }

    entries, err := os.ReadDir(path)
    if err != nil {
        return "", fmt.Errorf("failed to read directory: %w", err)
    }

    var files []string
    for _, entry := range entries {
        prefix := "📄"
        if entry.IsDir() {
            prefix = "📁"
        }
        files = append(files, fmt.Sprintf("%s %s", prefix, entry.Name()))
    }

    return strings.Join(files, "\n"), nil
}

