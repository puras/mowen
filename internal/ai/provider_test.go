package ai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestOpenAIStreamsTheAnswerInParts reads the SSE of a model and writes
// every piece to the sink as it arrives.
func TestOpenAIStreamsTheAnswerInParts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer sk-test" {
			t.Errorf("unexpected authorization header: %q", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"莫\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"问\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	var out strings.Builder
	err := OpenAI{}.Stream(context.Background(), ChatRequest{
		Model:   "gpt-4o-mini",
		APIKey:  "sk-test",
		BaseURL: srv.URL,
	}, func(text string) error {
		out.WriteString(text)
		return nil
	})
	if err != nil {
		t.Fatalf("stream failed: %v", err)
	}
	if out.String() != "莫问" {
		t.Fatalf("unexpected answer: %q", out.String())
	}
}

// TestAnthropicStreamsTheAnswerInParts reads the SSE of Anthropic.
func TestAnthropicStreamsTheAnswerInParts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("x-api-key"); got != "sk-ant" {
			t.Errorf("unexpected api key header: %q", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":\"调\"}}\n\n")
		fmt.Fprint(w, "data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":\"得通\"}}\n\n")
		fmt.Fprint(w, "data: {\"type\":\"message_stop\"}\n\n")
	}))
	defer srv.Close()

	var out strings.Builder
	err := Anthropic{}.Stream(context.Background(), ChatRequest{
		Model:   "claude-3-5-sonnet",
		APIKey:  "sk-ant",
		BaseURL: srv.URL,
	}, func(text string) error {
		out.WriteString(text)
		return nil
	})
	if err != nil {
		t.Fatalf("stream failed: %v", err)
	}
	if out.String() != "调得通" {
		t.Fatalf("unexpected answer: %q", out.String())
	}
}

// TestOllamaStreamsTheAnswerInParts reads the newline JSON of a local
// Ollama server.
func TestOllamaStreamsTheAnswerInParts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprint(w, "{\"message\":{\"content\":\"才算\"}}\n")
		fmt.Fprint(w, "{\"message\":{\"content\":\"写完\"}}\n")
	}))
	defer srv.Close()

	var out strings.Builder
	err := Ollama{}.Stream(context.Background(), ChatRequest{
		Model:   "qwen2.5",
		BaseURL: srv.URL,
	}, func(text string) error {
		out.WriteString(text)
		return nil
	})
	if err != nil {
		t.Fatalf("stream failed: %v", err)
	}
	if out.String() != "才算写完" {
		t.Fatalf("unexpected answer: %q", out.String())
	}
}

// TestTheModelErrorIsInChinese checks the message the user reads when the
// model refuses the request.
func TestTheModelErrorIsInChinese(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
	}))
	defer srv.Close()

	err := OpenAI{}.Stream(context.Background(), ChatRequest{
		Model:   "gpt-4o-mini",
		APIKey:  "sk-wrong",
		BaseURL: srv.URL,
	}, func(string) error { return nil })
	if err == nil {
		t.Fatal("the model refused the request")
	}
	if !strings.Contains(err.Error(), "模型返回了") {
		t.Fatalf("unexpected message: %v", err)
	}
}
