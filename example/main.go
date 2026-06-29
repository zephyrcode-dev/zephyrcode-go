package main

import (
	"fmt"
	"os"

	"github.com/zephyrcode-dev/zephyrcode-go"
)

func main() {
	apiKey := os.Getenv("ZEPHYRCODE_API_KEY")
	if apiKey == "" {
		apiKey = "zephyr-yourname-xxx"
	}

	client := zephyrcode.New(apiKey)

	// List models
	fmt.Println("=== Models ===")
	models, err := client.Models.List()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	for _, m := range models {
		fmt.Printf("  %s — %s\n", m.ID, m.Label)
	}

	// Stream a chat completion
	fmt.Println("\n=== Chat Stream ===")
	err = client.Chat.Stream("Say hello in one word", "z-code-ultra", "code", func(chunk zephyrcode.Chunk) {
		switch chunk.Type {
		case "content":
			fmt.Print(chunk.Delta)
		case "done":
			fmt.Printf("\n  [Done — tools used: %d]\n", chunk.ToolsUsed)
		}
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	// Non-streaming chat
	fmt.Println("\n=== Chat Create ===")
	resp, err := client.Chat.Create(&zephyrcode.ChatRequest{
		Message: "What is 2+2?",
		Model:   "z-code-pro",
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("  Response: %s\n", resp.Content)
}
