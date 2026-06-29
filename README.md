# ZephyrCode Go SDK

<div align="center">

**Official Go SDK for [ZephyrCode](https://zephyrcode.space-z.ai) — the AI coding agent platform**

[![Go 1.21+](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://golang.org/)
[![License: UNLICENSED](https://img.shields.io/badge/license-UNLICENSED-red.svg)](LICENSE)

</div>

---

## Installation

```bash
go get github.com/zephyrcode-dev/zephyrcode-go
```

## Quickstart

### 1. Get an API key

Create one at [zephyrcode.space-z.ai/apikey](https://zephyrcode.space-z.ai/apikey). Your key will look like:

```
zephyr-yourname-aBcD123eFgH456...
```

### 2. Stream a chat completion

```go
package main

import (
    "fmt"
    "github.com/zephyrcode-dev/zephyrcode-go"
)

func main() {
    client := zephyrcode.New("zephyr-yourname-xxx")

    err := client.Chat.Stream("Build a React login form", "z-code-ultra", "code", func(chunk zephyrcode.Chunk) {
        if chunk.Type == "content" {
            fmt.Print(chunk.Delta)
        } else if chunk.Type == "done" {
            fmt.Printf("\n\nDone — tools used: %d\n", chunk.ToolsUsed)
        }
    })
    if err != nil {
        panic(err)
    }
}
```

### 3. Non-streaming response

```go
resp, err := client.Chat.Create(&zephyrcode.ChatRequest{
    Message: "Explain goroutines in Go",
    Model:   "z-code-pro",
})
if err != nil {
    panic(err)
}
fmt.Println(resp.Content)
fmt.Printf("Reasoning steps: %d\n", len(resp.Reasoning))
fmt.Printf("Tool calls: %d\n", len(resp.ToolCalls))
```

---

## API Reference

### `zephyrcode.New(apiKey)` → `*Client`

### `client.Chat.Stream(message, model, mode, onChunk)` → `error`

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `message` | `string` | required | A single user message |
| `model` | `string` | `"z-code-ultra"` | Model ID |
| `mode` | `string` | `"code"` | Agent mode |
| `onChunk` | `func(Chunk)` | required | Callback for each event |

### `client.Chat.Create(req)` → `*ChatResponse, error`

### `client.TTS.Create(req)` → `*TTSResponse, error`

```go
audio, err := client.TTS.Create(&zephyrcode.TTSRequest{
    Text:  "Hello, welcome to ZephyrCode!",
    Voice: "rachel",
    Speed: 1.0,
})
if err != nil {
    panic(err)
}
os.WriteFile("welcome.wav", audio.Audio, 0644)
```

### `client.APIKeys` — API Key Management

```go
keys, _ := client.APIKeys.List()
newKey, _ := client.APIKeys.Create(&zephyrcode.CreateAPIKeyRequest{
    Name:        "Production",
    Permissions: "all",
    Expiration:  "60d",
    Credit:      100.0,
    Project:     "My App",
    Username:    "yourname",
})
client.APIKeys.Revoke(newKey.ID)
client.APIKeys.Delete(newKey.ID)
```

### `client.Projects` — Project Management

```go
projects, _ := client.Projects.List()
project, _ := client.Projects.Create("My App")
client.Projects.Delete(project.ID)
```

### `client.Models` — Model Information

```go
models, _ := client.Models.List()
for _, m := range models {
    fmt.Printf("%s — %s\n", m.ID, m.Label)
}
```

---

## Models

| Model | ID | Best for |
|-------|----|----------|
| Z Code Ultra | `z-code-ultra` | Frontier reasoning, multi-file refactors |
| Z Code Pro | `z-code-pro` | Everyday coding, quick fixes |
| Z Code Local | `z-code-local` | On-device, privacy-first |

## Error Handling

```go
resp, err := client.Chat.Create(&zephyrcode.ChatRequest{Message: "Hello"})
if err != nil {
    if errors.Is(err, zephyrcode.ErrAuthentication) {
        fmt.Println("Invalid API key")
    } else if errors.Is(err, zephyrcode.ErrRateLimit) {
        fmt.Println("Rate limited")
    } else if errors.Is(err, zephyrcode.ErrStream) {
        fmt.Println("Stream error:", err)
    } else {
        fmt.Println("API error:", err)
    }
}
```

## Automatic Retries

The SDK automatically retries on **502, 503, 504** status codes — up to 3 times with exponential backoff.

## License

Proprietary © ZephyrCode Labs. This SDK is closed-source. All rights reserved.

## Links

- **Documentation:** [zephyrcode.space-z.ai/docs](https://zephyrcode.space-z.ai/docs)
- **API Keys:** [zephyrcode.space-z.ai/apikey](https://zephyrcode.space-z.ai/apikey)
- **Support:** hackerkk826@gmail.com
