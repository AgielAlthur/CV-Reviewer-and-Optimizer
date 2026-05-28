package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	openai "github.com/sashabaranov/go-openai"
)

// Client scores a resume against a job/role using an LLM.
type Client interface {
	Score(ctx context.Context, req ScoreRequest) (ScoreResponse, error)
	OptimizeCV(ctx context.Context, req OptimizeCVRequest) (string, error)
}

// OpenAIClient implements Client using OpenAI chat completions with structured outputs.
//
// When baseURL is empty it targets the OpenAI cloud API and enforces strict
// json_schema response format. When baseURL is non-empty it targets an
// OpenAI-compatible endpoint (e.g. Ollama at http://localhost:11434/v1)
// and downgrades to json_object response format, inlining the JSON schema in
// the user prompt as a reminder. This trade-off is documented in
// docs/AI_RUBRIC.md (Local model alternative).
type OpenAIClient struct {
	api     *openai.Client
	model   string
	isLocal bool
}

// NewOpenAIClient constructs a new OpenAI-backed Client.
// timeout is applied per-request via context derived from the call site.
// baseURL, if non-empty, switches the client to local-compatible mode.
func NewOpenAIClient(apiKey, baseURL, model string, timeout time.Duration) *OpenAIClient {
	cfg := openai.DefaultConfig(apiKey)
	isLocal := false
	if baseURL != "" {
		cfg.BaseURL = baseURL
		isLocal = true
	}
	// SDK has its own http client; timeout is enforced via context downstream.
	_ = timeout
	return &OpenAIClient{
		api:     openai.NewClientWithConfig(cfg),
		model:   model,
		isLocal: isLocal,
	}
}

// Score runs the AI scoring call and returns the parsed structured response.
func (c *OpenAIClient) Score(ctx context.Context, req ScoreRequest) (ScoreResponse, error) {
	if c.api == nil {
		return ScoreResponse{}, errors.New("openai client not configured")
	}
	sys, user := BuildMessages(req)

	schemaBytes, err := json.Marshal(ResponseJSONSchema())
	if err != nil {
		return ScoreResponse{}, fmt.Errorf("marshal schema: %w", err)
	}

	chatReq := openai.ChatCompletionRequest{
		Model:       c.model,
		Temperature: 0.2,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: sys},
			{Role: openai.ChatMessageRoleUser, Content: user},
		},
	}

	if c.isLocal {
		// Local OpenAI-compatible servers (Ollama etc.) do not reliably honor
		// strict json_schema. Use json_object and inline the schema as a
		// reminder in the user message.
		reminder := "\n\nIMPORTANT: Respond with a single JSON object only. " +
			"No prose, no code fences. The object MUST conform to this JSON schema:\n```json\n" +
			string(schemaBytes) + "\n```"
		chatReq.Messages[1].Content += reminder
		chatReq.ResponseFormat = &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONObject,
		}
	} else {
		chatReq.ResponseFormat = &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONSchema,
			JSONSchema: &openai.ChatCompletionResponseFormatJSONSchema{
				Name:   "ResumeReviewResult",
				Strict: true,
				Schema: json.RawMessage(schemaBytes),
			},
		}
	}

	resp, err := c.api.CreateChatCompletion(ctx, chatReq)
	if err != nil {
		return ScoreResponse{}, fmt.Errorf("openai chat: %w", err)
	}
	if len(resp.Choices) == 0 {
		return ScoreResponse{}, errors.New("openai returned no choices")
	}

	var parsed ScoreResponse
	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &parsed); err != nil {
		return ScoreResponse{}, fmt.Errorf("decode ai json: %w", err)
	}
	return parsed, nil
}

// OptimizeCV asks the LLM to rewrite the resume based on the review feedback.
// Returns the rewritten resume as markdown text (no structured schema).
func (c *OpenAIClient) OptimizeCV(ctx context.Context, req OptimizeCVRequest) (string, error) {
	if c.api == nil {
		return "", errors.New("openai client not configured")
	}
	sys, user := BuildOptimizeMessages(req)

	chatReq := openai.ChatCompletionRequest{
		Model:       c.model,
		Temperature: 0.4,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: sys},
			{Role: openai.ChatMessageRoleUser, Content: user},
		},
	}

	resp, err := c.api.CreateChatCompletion(ctx, chatReq)
	if err != nil {
		return "", fmt.Errorf("openai chat: %w", err)
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("openai returned no choices")
	}
	return resp.Choices[0].Message.Content, nil
}
