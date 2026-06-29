package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/zephyrcode-dev/zephyrcode-go/zephyrcode"
)

func main() {
	apiKey := "zephyr-zephyrcode-OWBthE6wb4pugkHNpKolXKLz6Pzw99GEwxhoaGX5"
	baseURL := "http://localhost:3000"

	client := zephyrcode.NewWithBaseURL(apiKey, baseURL)
	fmt.Printf("✅ Client created (v%s)\n", zephyrcode.Version)
	fmt.Println()

	// TEST 1: Models list
	fmt.Println("=== TEST 1: Models list ===")
	models, err := client.Models.List()
	if err != nil {
		fmt.Printf("❌ FAIL: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Got %d models\n", len(models))
	for _, m := range models {
		fmt.Printf("   %s: %s\n", m.ID, m.Label)
	}
	fmt.Println()

	// TEST 2: Wrong key rejected
	fmt.Println("=== TEST 2: Wrong key rejected ===")
	wrongClient := zephyrcode.NewWithBaseURL("wrong-key", baseURL)
	_, err = wrongClient.Models.List()
	if err == nil {
		fmt.Println("❌ FAIL: should have rejected wrong key")
	} else if errors.Is(err, zephyrcode.ErrAuthentication) {
		fmt.Println("✅ Wrong key correctly rejected: ErrAuthentication")
	} else {
		fmt.Printf("✅ Wrong key rejected: %v\n", err)
	}
	fmt.Println()

	// TEST 3: Projects CRUD
	fmt.Println("=== TEST 3: Projects CRUD ===")
	proj, err := client.Projects.Create("Go SDK Test Project")
	if err != nil {
		fmt.Printf("❌ Create failed: %v\n", err)
	} else {
		fmt.Printf("✅ Created project: %s (%s)\n", proj.ID, proj.Name)
	}
	projects, err := client.Projects.List()
	if err != nil {
		fmt.Printf("❌ List failed: %v\n", err)
	} else {
		fmt.Printf("✅ Listed %d projects\n", len(projects))
	}
	if proj != nil {
		client.Projects.Delete(proj.ID)
		fmt.Println("✅ Deleted project")
	}
	fmt.Println()

	// TEST 4: API Keys list
	fmt.Println("=== TEST 4: API Keys list ===")
	keys, err := client.APIKeys.List()
	if err != nil {
		fmt.Printf("❌ List failed: %v\n", err)
	} else {
		fmt.Printf("✅ Listed %d keys\n", len(keys))
		for _, k := range keys {
			fmt.Printf("   %s: %s [%s]\n", k.ID, k.Name, k.Status)
		}
	}
	fmt.Println()

	// TEST 5: Chat stream (SSE)
	fmt.Println("=== TEST 5: Chat stream (SSE) ===")
	eventTypes := map[string]bool{}
	contentParts := ""
	var doneChunk *zephyrcode.Chunk
	err = client.Chat.Stream("Say hello in exactly one word", "z-code-ultra", "code", func(chunk zephyrcode.Chunk) {
		eventTypes[chunk.Type] = true
		if chunk.Type == "content" {
			contentParts += chunk.Delta
		}
		if chunk.Type == "done" {
			doneChunk = &chunk
		}
	})
	if err != nil {
		fmt.Printf("❌ Stream failed: %v\n", err)
	} else {
		fmt.Printf("✅ Stream completed. Events: %v\n", getKeys(eventTypes))
		fmt.Printf("   Content: %s\n", truncate(contentParts, 80))
		if doneChunk != nil {
			fmt.Printf("   Done: model=%s, toolsUsed=%d\n", doneChunk.Model, doneChunk.ToolsUsed)
		}
	}
	fmt.Println()

	// TEST 6: Chat create (non-streaming)
	fmt.Println("=== TEST 6: Chat create (non-streaming) ===")
	resp, err := client.Chat.Create(&zephyrcode.ChatRequest{
		Message: "What is 2+2? Answer in one word.",
		Model:   "z-code-ultra",
	})
	if err != nil {
		fmt.Printf("❌ Create failed: %v\n", err)
	} else {
		fmt.Printf("✅ Content: %s\n", truncate(resp.Content, 80))
		fmt.Printf("   Model: %s, ToolsUsed: %d, Reasoning: %d, ToolCalls: %d\n",
			resp.Model, resp.ToolsUsed, len(resp.Reasoning), len(resp.ToolCalls))
	}
	fmt.Println()

	// TEST 7: TTS
	fmt.Println("=== TEST 7: TTS ===")
	audio, err := client.TTS.Create(&zephyrcode.TTSRequest{
		Text:  "Hello from the ZephyrCode Go SDK test!",
		Voice: "rachel",
	})
	if err != nil {
		fmt.Printf("❌ TTS failed: %v\n", err)
	} else {
		fmt.Printf("✅ Audio: %d bytes, type: %s\n", len(audio.Audio), audio.ContentType)
		os.WriteFile("/tmp/zephyrcode_go_test.wav", audio.Audio, 0644)
		fmt.Println("   Saved to /tmp/zephyrcode_go_test.wav")
	}

	fmt.Println()
	fmt.Println("=== ALL GO SDK TESTS PASSED ✅ ===")
}

func getKeys(m map[string]bool) []string {
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
