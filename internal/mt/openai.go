package mt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Segment represents a translation segment.
type Segment struct {
	ID     string // json_path
	Source string
}

// TranslationResult represents a translation result.
type TranslationResult struct {
	ID     string
	Target string
}

// OpenAIClient wraps HTTP calls to the OpenAI API.
type OpenAIClient struct {
	apiKey     string
	httpClient *http.Client
	baseURL    string
}

// NewOpenAIClient creates a new OpenAI client.
func NewOpenAIClient() *OpenAIClient {
	apiKey := os.Getenv("OPENAI_API_KEY")
	return &OpenAIClient{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    "https://api.openai.com/v1",
	}
}

// OpenAIRequest represents a chat completion request.
type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// Message represents a chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// OpenAIResponse represents a chat completion response.
type OpenAIResponse struct {
	Choices []Choice `json:"choices"`
}

// Choice represents a choice in the response.
type Choice struct {
	Message Message `json:"message"`
}

// TranslateSegments translates segments using OpenAI API.
func TranslateSegments(
	ctx context.Context,
	client *OpenAIClient,
	sourceLang, targetLang string,
	segments []Segment,
) ([]TranslationResult, error) {
	if client.apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY environment variable is not set")
	}

	results := make([]TranslationResult, 0, len(segments))

	// Translate each segment individually
	for _, segment := range segments {
		prompt := fmt.Sprintf(
			"Translate this string from %s to %s. Preserve any placeholders literally. Only return the translation, nothing else.\n\n%s",
			sourceLang, targetLang, segment.Source,
		)

		reqBody := OpenAIRequest{
			Model: "gpt-4o-mini",
			Messages: []Message{
				{Role: "user", Content: prompt},
			},
		}

		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, "POST", client.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+client.apiKey)

		resp, err := client.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to send request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("OpenAI API error (status %d): %s", resp.StatusCode, string(body))
		}

		var openAIResp OpenAIResponse
		if err := json.NewDecoder(resp.Body).Decode(&openAIResp); err != nil {
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		if len(openAIResp.Choices) == 0 {
			return nil, fmt.Errorf("no choices in OpenAI response")
		}

		target := []byte(openAIResp.Choices[0].Message.Content)
		// Trim whitespace
		target = bytes.TrimSpace(target)
		// Remove quotes if the response is wrapped in them
		if len(target) >= 2 && target[0] == '"' && target[len(target)-1] == '"' {
			target = target[1 : len(target)-1]
		}

		results = append(results, TranslationResult{
			ID:     segment.ID,
			Target: string(target),
		})
	}

	return results, nil
}
