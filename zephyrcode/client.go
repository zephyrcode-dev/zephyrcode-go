package zephyrcode

import (
        "bufio"
        "bytes"
        "encoding/json"
        "fmt"
        "io"
        "net/http"
        "strings"
        "time"
)

const (
        defaultBaseURL      = "https://zephyrcode.space-z.ai"
        defaultTimeout      = 60 * time.Second
        defaultStreamTimeout = 120 * time.Second
        userAgent           = "zephyrcode-go/" + Version
        maxRetries          = 3
)

// Client is the main ZephyrCode SDK client.
type Client struct {
        APIKey  string
        BaseURL string
        HTTP    *http.Client

        // Resources
        Chat     *ChatResource
        TTS      *TTSResource
        APIKeys  *APIKeysResource
        Projects *ProjectsResource
        Models   *ModelsResource
}

// New creates a new ZephyrCode client with the given API key.
//
//      client := zephyrcode.New("zephyr-yourname-xxx")
func New(apiKey string) *Client {
        c := &Client{
                APIKey:  apiKey,
                BaseURL: defaultBaseURL,
                HTTP: &http.Client{
                        Timeout: defaultTimeout,
                },
        }
        c.Chat = &ChatResource{client: c}
        c.TTS = &TTSResource{client: c}
        c.APIKeys = &APIKeysResource{client: c}
        c.Projects = &ProjectsResource{client: c}
        c.Models = &ModelsResource{client: c}
        return c
}

// NewWithBaseURL creates a new client with a custom base URL (for testing).
func NewWithBaseURL(apiKey, baseURL string) *Client {
        c := New(apiKey)
        c.BaseURL = strings.TrimSuffix(baseURL, "/")
        return c
}

// doWithRetry executes an HTTP request with automatic retry on 502/503/504.
func (c *Client) doWithRetry(req *http.Request) (*http.Response, error) {
        var lastResp *http.Response
        var lastErr error

        for attempt := 0; attempt <= maxRetries; attempt++ {
                resp, err := c.HTTP.Do(req)
                if err != nil {
                        lastErr = err
                        if attempt < maxRetries {
                                time.Sleep(time.Duration(1<<attempt) * time.Second)
                                continue
                        }
                        return nil, &APIError{StatusCode: 0, Message: fmt.Sprintf("request failed after %d attempts: %v", maxRetries+1, err)}
                }

                // Retry on 502/503/504
                if resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504 {
                        if attempt < maxRetries {
                                body, _ := io.ReadAll(resp.Body)
                                resp.Body.Close()
                                _ = body
                                time.Sleep(time.Duration(1<<attempt) * time.Second)
                                // Recreate the request body if needed
                                if req.Body != nil && req.GetBody != nil {
                                        newBody, _ := req.GetBody()
                                        req, _ = http.NewRequest(req.Method, req.URL.String(), newBody)
                                        c.setHeaders(req)
                                }
                                continue
                        }
                }

                lastResp = resp
                return resp, nil
        }

        if lastResp != nil {
                return lastResp, nil
        }
        return nil, lastErr
}

func (c *Client) setHeaders(req *http.Request) {
        req.Header.Set("Authorization", "Bearer "+c.APIKey)
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("User-Agent", userAgent)
}

func (c *Client) url(path string) string {
        if strings.HasPrefix(path, "http") {
                return path
        }
        return c.BaseURL + path
}

// handleResponseError checks the HTTP response for errors and returns an appropriate error.
func handleResponseError(resp *http.Response) error {
        if resp.StatusCode == 401 {
                return ErrAuthentication
        }
        if resp.StatusCode == 429 {
                return ErrRateLimit
        }
        if resp.StatusCode >= 400 {
                body, _ := io.ReadAll(resp.Body)
                var errBody struct {
                        Error   string `json:"error"`
                        Message string `json:"message"`
                }
                _ = json.Unmarshal(body, &errBody)
                msg := errBody.Error
                if msg == "" {
                        msg = errBody.Message
                }
                if msg == "" {
                        msg = string(body)
                }
                return &APIError{StatusCode: resp.StatusCode, Message: msg, Body: string(body)}
        }
        return nil
}

// doJSON sends a request and parses the JSON response.
func (c *Client) doJSON(method, path string, body interface{}, result interface{}) error {
        var bodyReader io.Reader
        if body != nil {
                data, err := json.Marshal(body)
                if err != nil {
                        return fmt.Errorf("failed to marshal request: %w", err)
                }
                bodyReader = bytes.NewReader(data)
        }

        req, err := http.NewRequest(method, c.url(path), bodyReader)
        if err != nil {
                return err
        }
        c.setHeaders(req)

        resp, err := c.doWithRetry(req)
        if err != nil {
                return err
        }
        defer resp.Body.Close()

        if err := handleResponseError(resp); err != nil {
                return err
        }

        if result != nil {
                if err := json.NewDecoder(resp.Body).Decode(result); err != nil && err != io.EOF {
                        return fmt.Errorf("failed to decode response: %w", err)
                }
        }
        return nil
}

// doRaw sends a request and returns the raw response body (for binary responses like audio).
func (c *Client) doRaw(method, path string, body interface{}) (*http.Response, error) {
        var bodyReader io.Reader
        if body != nil {
                data, err := json.Marshal(body)
                if err != nil {
                        return nil, fmt.Errorf("failed to marshal request: %w", err)
                }
                bodyReader = bytes.NewReader(data)
        }

        req, err := http.NewRequest(method, c.url(path), bodyReader)
        if err != nil {
                return nil, err
        }
        c.setHeaders(req)

        resp, err := c.doWithRetry(req)
        if err != nil {
                return nil, err
        }

        if err := handleResponseError(resp); err != nil {
                resp.Body.Close()
                return nil, err
        }

        return resp, nil
}

// --- Chat Resource ---

// ChatResource provides access to chat completion endpoints.
type ChatResource struct {
        client *Client
}

// Create creates a (non-streaming) chat completion.
func (c *ChatResource) Create(req *ChatRequest) (*ChatResponse, error) {
        if req.Model == "" {
                req.Model = "z-code-ultra"
        }
        if req.Mode == "" {
                req.Mode = "code"
        }
        if req.Message != "" {
                req.Messages = []Message{{Role: RoleUser, Content: req.Message}}
        }

        // Collect all content from the stream
        var contentParts []string
        var reasoningParts []string
        var toolCalls []ToolCallInfo
        var plan *PlanInfo
        doneStats := &ChatResponse{}

        err := c.Stream(req.Message, req.Model, req.Mode, func(chunk Chunk) {
                switch chunk.Type {
                case "content":
                        contentParts = append(contentParts, chunk.Delta)
                case "reasoning":
                        reasoningParts = append(reasoningParts, chunk.Text)
                case "tool_call":
                        toolCalls = append(toolCalls, ToolCallInfo{
                                ID:   chunk.ID,
                                Name: chunk.Name,
                                Args: chunk.Args,
                        })
                case "plan":
                        plan = &PlanInfo{
                                Goal:           chunk.Goal,
                                EstimatedSteps: chunk.EstimatedSteps,
                                Steps:          chunk.Steps,
                        }
                case "done":
                        doneStats.Model = chunk.Model
                        doneStats.Mode = chunk.Mode
                        doneStats.ToolsUsed = chunk.ToolsUsed
                        doneStats.FallbackUsed = chunk.FallbackUsed
                }
        })
        if err != nil {
                return nil, err
        }

        content := ""
        for _, p := range contentParts {
                content += p
        }

        return &ChatResponse{
                Content:      content,
                Model:        doneStats.Model,
                Mode:         doneStats.Mode,
                ToolsUsed:    doneStats.ToolsUsed,
                FallbackUsed: doneStats.FallbackUsed,
                Reasoning:    reasoningParts,
                ToolCalls:    toolCalls,
                Plan:         plan,
        }, nil
}

// Stream streams a chat completion, calling onChunk for each event.
func (c *ChatResource) Stream(message, model, mode string, onChunk func(Chunk)) error {
        return c.StreamWithMessages([]Message{{Role: RoleUser, Content: message}}, model, mode, true, nil, onChunk)
}

// StreamWithMessages streams a chat completion with full message history.
func (c *ChatResource) StreamWithMessages(messages []Message, model, mode string, thinking bool, projectCtx *ProjectContext, onChunk func(Chunk)) error {
        if model == "" {
                model = "z-code-ultra"
        }
        if mode == "" {
                mode = "code"
        }

        reqBody := map[string]interface{}{
                "messages": messages,
                "model":    model,
                "mode":     mode,
                "thinking": thinking,
        }
        if projectCtx != nil {
                reqBody["projectContext"] = projectCtx
        }

        data, err := json.Marshal(reqBody)
        if err != nil {
                return err
        }

        req, err := http.NewRequest("POST", c.client.url("/api/agent"), bytes.NewReader(data))
        if err != nil {
                return err
        }
        c.client.setHeaders(req)

        resp, err := c.client.doWithRetry(req)
        if err != nil {
                return err
        }
        defer resp.Body.Close()

        if err := handleResponseError(resp); err != nil {
                return err
        }

        // Parse the SSE stream
        scanner := bufio.NewScanner(resp.Body)
        scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024) // 1MB buffer

        var currentEvent string
        var dataBuffer []string

        for scanner.Scan() {
                line := scanner.Text()

                if line == "" {
                        // Event boundary
                        if currentEvent != "" && len(dataBuffer) > 0 {
                                dataStr := strings.Join(dataBuffer, "\n")
                                var raw map[string]interface{}
                                if err := json.Unmarshal([]byte(dataStr), &raw); err != nil {
                                        raw = map[string]interface{}{"raw": dataStr}
                                }
                                chunk := buildChunk(currentEvent, raw)
                                if chunk.Type == "error" {
                                        return fmt.Errorf("%w: %s", ErrStream, chunk.Message)
                                }
                                onChunk(chunk)
                                if chunk.Type == "done" {
                                        return nil
                                }
                        }
                        currentEvent = ""
                        dataBuffer = nil
                        continue
                }

                if strings.HasPrefix(line, "event: ") {
                        currentEvent = strings.TrimSpace(line[7:])
                } else if strings.HasPrefix(line, "data: ") {
                        dataBuffer = append(dataBuffer, strings.TrimSpace(line[6:]))
                }
        }

        return scanner.Err()
}

func buildChunk(eventType string, data map[string]interface{}) Chunk {
        chunk := Chunk{Type: eventType}

        switch eventType {
        case "meta":
                chunk.Model = getString(data, "model")
                chunk.Mode = getString(data, "mode")
                chunk.TS = getInt64(data, "ts")
        case "plan":
                chunk.Goal = getString(data, "goal")
                chunk.EstimatedSteps = int(getInt64(data, "estimatedSteps"))
                if steps, ok := data["steps"].([]interface{}); ok {
                        for _, s := range steps {
                                if sm, ok := s.(map[string]interface{}); ok {
                                        chunk.Steps = append(chunk.Steps, PlanStep{
                                                Index:   int(getInt64(sm, "index")),
                                                Tool:    getString(sm, "tool"),
                                                Thought: getString(sm, "thought"),
                                                Status:  getString(sm, "status"),
                                        })
                                }
                        }
                }
        case "reasoning":
                chunk.Text = getString(data, "text")
                chunk.TS = getInt64(data, "ts")
        case "tool_call":
                chunk.ID = getString(data, "id")
                chunk.Name = getString(data, "name")
                if args, ok := data["args"].(map[string]interface{}); ok {
                        chunk.Args = args
                }
                chunk.TS = getInt64(data, "ts")
        case "tool_result":
                chunk.ToolCallID = getString(data, "id")
                chunk.Name = getString(data, "name")
                chunk.Status = getString(data, "status")
                chunk.Summary = getString(data, "summary")
                chunk.Detail = data["detail"]
                chunk.DurationMs = int(getInt64(data, "duration_ms"))
                chunk.TS = getInt64(data, "ts")
        case "content":
                chunk.Delta = getString(data, "delta")
                chunk.Done = getBool(data, "done")
        case "done":
                chunk.TS = getInt64(data, "ts")
                chunk.Model = getString(data, "model")
                chunk.Mode = getString(data, "mode")
                chunk.ToolsUsed = int(getInt64(data, "tools_used"))
                chunk.FallbackUsed = getBool(data, "fallback_used")
        case "error":
                chunk.Message = getString(data, "message")
                if chunk.Message == "" {
                        chunk.Message = getString(data, "error")
                }
        }

        return chunk
}

func getString(m map[string]interface{}, key string) string {
        if v, ok := m[key]; ok {
                if s, ok := v.(string); ok {
                        return s
                }
        }
        return ""
}

func getInt64(m map[string]interface{}, key string) int64 {
        if v, ok := m[key]; ok {
                switch n := v.(type) {
                case float64:
                        return int64(n)
                case int64:
                        return n
                case int:
                        return int64(n)
                }
        }
        return 0
}

func getBool(m map[string]interface{}, key string) bool {
        if v, ok := m[key]; ok {
                if b, ok := v.(bool); ok {
                        return b
                }
        }
        return false
}

// --- TTS Resource ---

// TTSResource provides access to text-to-speech endpoints.
type TTSResource struct {
        client *Client
}

// Create generates speech from text.
func (t *TTSResource) Create(req *TTSRequest) (*TTSResponse, error) {
        if req.Voice == "" {
                req.Voice = "rachel"
        }
        if req.Speed == 0 {
                req.Speed = 1.0
        }

        resp, err := t.client.doRaw("POST", "/api/tts", req)
        if err != nil {
                return nil, err
        }
        defer resp.Body.Close()

        audio, err := io.ReadAll(resp.Body)
        if err != nil {
                return nil, fmt.Errorf("failed to read audio: %w", err)
        }

        return &TTSResponse{
                Audio:       audio,
                ContentType: resp.Header.Get("Content-Type"),
        }, nil
}

// --- API Keys Resource ---

// APIKeysResource provides access to API key management endpoints.
type APIKeysResource struct {
        client *Client
}

// List returns all API keys for the current user.
func (a *APIKeysResource) List() ([]APIKey, error) {
        var result struct {
                Keys []APIKey `json:"keys"`
        }
        if err := a.client.doJSON("GET", "/api/apikeys", nil, &result); err != nil {
                return nil, err
        }
        return result.Keys, nil
}

// Get returns a single API key by ID.
func (a *APIKeysResource) Get(keyID string) (*APIKey, error) {
        var key APIKey
        if err := a.client.doJSON("GET", "/api/apikeys/"+keyID, nil, &key); err != nil {
                return nil, err
        }
        return &key, nil
}

// Create creates a new API key.
func (a *APIKeysResource) Create(req *CreateAPIKeyRequest) (*CreatedAPIKey, error) {
        if req.Permissions == "" {
                req.Permissions = "all"
        }
        if req.Expiration == "" {
                req.Expiration = "never"
        }
        if req.Project == "" {
                req.Project = "Default project"
        }
        if req.OwnedBy == "" {
                req.OwnedBy = "user"
        }
        var key CreatedAPIKey
        if err := a.client.doJSON("POST", "/api/apikeys", req, &key); err != nil {
                return nil, err
        }
        return &key, nil
}

// Revoke revokes an API key (cannot be undone).
func (a *APIKeysResource) Revoke(keyID string) error {
        return a.client.doJSON("POST", "/api/apikeys/"+keyID+"/revoke", nil, nil)
}

// Delete permanently deletes an API key.
func (a *APIKeysResource) Delete(keyID string) error {
        return a.client.doJSON("DELETE", "/api/apikeys/"+keyID, nil, nil)
}

// --- Projects Resource ---

// ProjectsResource provides access to project management endpoints.
type ProjectsResource struct {
        client *Client
}

// List returns all projects for the current user.
func (p *ProjectsResource) List() ([]Project, error) {
        var result struct {
                Projects []Project `json:"projects"`
        }
        if err := p.client.doJSON("GET", "/api/projects", nil, &result); err != nil {
                return nil, err
        }
        return result.Projects, nil
}

// Create creates a new project.
func (p *ProjectsResource) Create(name string) (*Project, error) {
        var project Project
        if err := p.client.doJSON("POST", "/api/projects", map[string]string{"name": name}, &project); err != nil {
                return nil, err
        }
        return &project, nil
}

// Get returns a single project by ID.
func (p *ProjectsResource) Get(projectID string) (*Project, error) {
        var project Project
        if err := p.client.doJSON("GET", "/api/projects/"+projectID, nil, &project); err != nil {
                return nil, err
        }
        return &project, nil
}

// Delete deletes a project.
func (p *ProjectsResource) Delete(projectID string) error {
        return p.client.doJSON("DELETE", "/api/projects/"+projectID, nil, nil)
}

// --- Models Resource ---

// ModelsResource provides access to model information endpoints.
type ModelsResource struct {
        client *Client
}

// List returns all available models.
func (m *ModelsResource) List() ([]ModelInfo, error) {
        var result struct {
                Models []ModelInfo `json:"models"`
        }
        if err := m.client.doJSON("GET", "/api/models", nil, &result); err != nil {
                return nil, err
        }
        return result.Models, nil
}
