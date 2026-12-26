// Package ai talks to the model providers MoWen supports: OpenAI compatible
// APIs, Anthropic and a local Ollama.
package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Provider names.
const (
	ProviderOpenAI    = "openai"
	ProviderAnthropic = "anthropic"
	ProviderOllama    = "ollama"
)

// Message is one turn of a conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest is what a provider is asked.
type ChatRequest struct {
	System   string
	User     string
	Model    string
	APIKey   string
	BaseURL  string
	Provider string
}

// Provider streams the answer of a model.
type Provider interface {
	// Stream writes the pieces of the answer to sink as they arrive.
	Stream(ctx context.Context, req ChatRequest, sink func(string) error) error
}

// New returns the provider named in the request.
func New(provider string) Provider {
	switch provider {
	case ProviderAnthropic:
		return Anthropic{}
	case ProviderOllama:
		return Ollama{}
	default:
		return OpenAI{}
	}
}

func client(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	return &http.Client{Timeout: timeout}
}

// OpenAI talks to any OpenAI compatible API.
type OpenAI struct{}

// Stream sends the request and streams the answer.
func (p OpenAI) Stream(ctx context.Context, req ChatRequest, sink func(string) error) error {
	base := strings.TrimRight(req.BaseURL, "/")
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	payload := map[string]any{
		"model":    req.Model,
		"stream":   true,
		"messages": []Message{{Role: "system", Content: req.System}, {Role: "user", Content: req.User}},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if req.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+req.APIKey)
	}
	return streamSSE(httpReq, client(0), func(data string) (string, error) {
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return "", nil
		}
		if chunk.Error != nil {
			return "", errors.New(chunk.Error.Message)
		}
		if len(chunk.Choices) == 0 {
			return "", nil
		}
		return chunk.Choices[0].Delta.Content, nil
	}, sink)
}

// Anthropic talks to the Anthropic messages API.
type Anthropic struct{}

// Stream sends the request and streams the answer.
func (p Anthropic) Stream(ctx context.Context, req ChatRequest, sink func(string) error) error {
	base := strings.TrimRight(req.BaseURL, "/")
	if base == "" {
		base = "https://api.anthropic.com/v1"
	}
	payload := map[string]any{
		"model":      req.Model,
		"max_tokens": 4096,
		"stream":     true,
		"system":     req.System,
		"messages":   []Message{{Role: "user", Content: req.User}},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/messages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	if req.APIKey != "" {
		httpReq.Header.Set("x-api-key", req.APIKey)
	}
	return streamSSE(httpReq, client(0), func(data string) (string, error) {
		var event struct {
			Type  string `json:"type"`
			Delta struct {
				Text string `json:"text"`
			} `json:"delta"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			return "", nil
		}
		if event.Error != nil {
			return "", errors.New(event.Error.Message)
		}
		if event.Type != "content_block_delta" {
			return "", nil
		}
		return event.Delta.Text, nil
	}, sink)
}

// Ollama talks to a local Ollama server.
type Ollama struct{}

// Stream sends the request and streams the answer.
func (p Ollama) Stream(ctx context.Context, req ChatRequest, sink func(string) error) error {
	base := strings.TrimRight(req.BaseURL, "/")
	if base == "" {
		base = "http://localhost:11434"
	}
	payload := map[string]any{
		"model":  req.Model,
		"stream": true,
		"messages": []Message{
			{Role: "system", Content: req.System},
			{Role: "user", Content: req.User},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	return streamLines(httpReq, client(0), func(line string) (string, error) {
		var chunk struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal([]byte(line), &chunk); err != nil {
			return "", nil
		}
		if chunk.Error != "" {
			return "", errors.New(chunk.Error)
		}
		return chunk.Message.Content, nil
	}, sink)
}

func streamSSE(req *http.Request, c *http.Client, decode func(string) (string, error), sink func(string) error) error {
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("模型返回了 %s：%s", resp.Status, strings.TrimSpace(string(data)))
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return nil
		}
		text, err := decode(data)
		if err != nil {
			return err
		}
		if text == "" {
			continue
		}
		if err := sink(text); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func streamLines(req *http.Request, c *http.Client, decode func(string) (string, error), sink func(string) error) error {
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("模型返回了 %s：%s", resp.Status, strings.TrimSpace(string(data)))
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		text, err := decode(line)
		if err != nil {
			return err
		}
		if text == "" {
			continue
		}
		if err := sink(text); err != nil {
			return err
		}
	}
	return scanner.Err()
}
