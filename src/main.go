package main

import (
    "flag"
    "fmt"
    "log"
)

func main() {
    // Allow customization via command line
    serverURL := flag.String("server", "http://127.0.0.1:1234", "LM Studio server URL")
    model := flag.String("model", "qwen3-4b-thinking-2507-mlx", "Model to use")
    flag.Parse()

    // Connect everything
    client := NewLMStudioClient(*serverURL, *model)
    agent := NewAgent(client)

    fmt.Printf("Connecting to %s using model %s\n\n", *serverURL, *model)

    if err := agent.Run(); err != nil {
        log.Fatal(err)
    }
}