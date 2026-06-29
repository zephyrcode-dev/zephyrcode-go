// Package zephyrcode is the official Go SDK for the ZephyrCode AI coding agent platform.
//
// Usage:
//
//	client := zephyrcode.New("zephyr-yourname-xxx")
//	resp, err := client.Chat.Create(&zephyrcode.ChatRequest{
//	    Message: "Build a counter",
//	    Model:   "z-code-ultra",
//	})
//	fmt.Println(resp.Content)
//
// Streaming:
//
//	err := client.Chat.Stream("Build a counter", "z-code-ultra", "code", func(chunk zephyrcode.Chunk) {
//	    if chunk.Type == "content" {
//	        fmt.Print(chunk.Delta)
//	    }
//	})
//
// Documentation: https://zephyrcode.space-z.ai/docs
package zephyrcode

// Version is the SDK version.
const Version = "1.0.0"
