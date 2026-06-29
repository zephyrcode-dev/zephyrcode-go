package zephyrcode

// Role is the role of a message sender.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message represents a single chat message.
type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

// ChatRequest is the request for creating a chat completion.
type ChatRequest struct {
	// Message is a single user message (alternative to Messages).
	Message string `json:"-"`

	// Messages is the full conversation history.
	Messages []Message `json:"messages"`

	// Model is the model ID: "z-code-ultra", "z-code-pro", "z-code-local".
	Model string `json:"model"`

	// Mode is the agent mode: "code", "agentic", "architect", "debug", "review", "explain", "website", "mobile".
	Mode string `json:"mode"`

	// Thinking enables extended chain-of-thought reasoning.
	Thinking bool `json:"thinking"`

	// ProjectContext provides optional context about the project.
	ProjectContext *ProjectContext `json:"projectContext,omitempty"`
}

// ProjectContext provides context about the project being worked on.
type ProjectContext struct {
	Language  string   `json:"language,omitempty"`
	Framework string   `json:"framework,omitempty"`
	Files     []string `json:"files,omitempty"`
}

// ChatResponse is the response from a non-streaming chat completion.
type ChatResponse struct {
	Content       string         `json:"content"`
	Model         string         `json:"model"`
	Mode          string         `json:"mode"`
	ToolsUsed     int            `json:"toolsUsed"`
	FallbackUsed  bool           `json:"fallbackUsed"`
	Reasoning     []string       `json:"reasoning"`
	ToolCalls     []ToolCallInfo `json:"toolCalls"`
	Plan          *PlanInfo      `json:"plan"`
}

// ToolCallInfo contains information about a tool call made by the agent.
type ToolCallInfo struct {
	ID   string                 `json:"id"`
	Name string                 `json:"name"`
	Args map[string]interface{} `json:"args"`
}

// PlanInfo contains the agent's plan.
type PlanInfo struct {
	Goal           string     `json:"goal"`
	EstimatedSteps int        `json:"estimatedSteps"`
	Steps          []PlanStep `json:"steps"`
}

// PlanStep represents a single step in the agent's plan.
type PlanStep struct {
	Index  int    `json:"index"`
	Tool   string `json:"tool"`
	Thought string `json:"thought"`
	Status string `json:"status"`
}

// Chunk represents a streaming event from the agent.
type Chunk struct {
	// Type is the event type: "meta", "plan", "reasoning", "tool_call", "tool_result", "content", "done", "error".
	Type string `json:"type"`

	// Meta fields (Type == "meta")
	Model string `json:"model,omitempty"`
	Mode  string `json:"mode,omitempty"`
	TS    int64  `json:"ts,omitempty"`

	// Plan fields (Type == "plan")
	Goal           string     `json:"goal,omitempty"`
	Steps          []PlanStep `json:"steps,omitempty"`
	EstimatedSteps int        `json:"estimatedSteps,omitempty"`

	// Reasoning fields (Type == "reasoning")
	Text string `json:"text,omitempty"`

	// Tool call fields (Type == "tool_call")
	ID   string                 `json:"id,omitempty"`
	Name string                 `json:"name,omitempty"`
	Args map[string]interface{} `json:"args,omitempty"`

	// Tool result fields (Type == "tool_result")
	ToolCallID string      `json:"toolCallId,omitempty"`
	Status     string      `json:"status,omitempty"`
	Summary    string      `json:"summary,omitempty"`
	Detail     interface{} `json:"detail,omitempty"`
	DurationMs int         `json:"durationMs,omitempty"`

	// Content fields (Type == "content")
	Delta string `json:"delta,omitempty"`
	Done  bool   `json:"done,omitempty"`

	// Done fields (Type == "done")
	ToolsUsed    int  `json:"toolsUsed,omitempty"`
	FallbackUsed bool `json:"fallbackUsed,omitempty"`

	// Error fields (Type == "error")
	Message string `json:"message,omitempty"`
}

// TTSRequest is the request for text-to-speech synthesis.
type TTSRequest struct {
	Text           string  `json:"text"`
	Voice          string  `json:"voice"`
	Speed          float64 `json:"speed"`
	Translate      bool    `json:"translate"`
	TargetLanguage string  `json:"targetLanguage,omitempty"`
}

// TTSResponse is the response from text-to-speech synthesis.
type TTSResponse struct {
	Audio       []byte
	ContentType string
}

// APIKey represents an API key.
type APIKey struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	TrackingID   string  `json:"trackingId"`
	Key          string  `json:"key"`
	Status       string  `json:"status"`
	Permissions  string  `json:"permissions"`
	OwnedBy      string  `json:"ownedBy"`
	CreatedBy    string  `json:"createdBy"`
	CreatedAt    int64   `json:"createdAt"`
	LastUsed     *int64  `json:"lastUsed"`
	MonthlySpend float64 `json:"monthlySpend"`
	Expiration   string  `json:"expiration"`
	Credit       float64 `json:"credit"`
	Project      string  `json:"project"`
	ExpiresAt    *int64  `json:"expiresAt"`
}

// CreateAPIKeyRequest is the request for creating a new API key.
type CreateAPIKeyRequest struct {
	Name        string  `json:"name"`
	Permissions string  `json:"permissions"`
	Expiration  string  `json:"expiration"`
	Credit      float64 `json:"credit"`
	Project     string  `json:"project"`
	OwnedBy     string  `json:"ownedBy"`
	Username    string  `json:"username"`
}

// CreatedAPIKey is the response from creating a new API key.
type CreatedAPIKey struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Key         string  `json:"key"`
	TrackingID  string  `json:"trackingId"`
	Permissions string  `json:"permissions"`
	Expiration  string  `json:"expiration"`
	Project     string  `json:"project"`
	Credit      float64 `json:"credit"`
}

// Project represents a project.
type Project struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"createdAt"`
}

// ModelInfo represents a model available on the platform.
type ModelInfo struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Highlights  []string `json:"highlights"`
}
