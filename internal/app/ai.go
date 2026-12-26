package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"

	"mowen/internal/ai"
	"mowen/internal/model"
)

// AI service: the model that writes the documentation, suggests the
// assertions and explains the errors.
type AI struct{ App *App }

// Status returns the configuration of the AI, with the key hidden.
func (a AI) Status() model.AICfg {
	cfg := a.App.store.LoadConfig().AI
	if cfg.APIKey != "" {
		cfg.APIKey = "••••••"
	}
	return cfg
}

// SecretName is the name of the key in the system keychain.
const SecretName = "mowen-ai-key"

// SetKey stores the API key in the system keychain.
func (a AI) SetKey(key string) error {
	if key == "" {
		return mygo.Secrets.Delete(SecretName)
	}
	return mygo.Secrets.Set(SecretName, []byte(key))
}

// HasKey tells whether a key is available.
func (a AI) HasKey() bool {
	return a.key() != ""
}

func (a AI) key() string {
	cfg := a.App.store.LoadConfig().AI
	if cfg.APIKey != "" {
		return cfg.APIKey
	}
	if data, err := mygo.Secrets.Get(SecretName); err == nil {
		return strings.TrimSpace(string(data))
	}
	for _, name := range []string{"MOWEN_AI_KEY", "OPENAI_API_KEY", "ANTHROPIC_API_KEY"} {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	return ""
}

// SentFields lists what a request would send to the model.
func (a AI) SentFields(req model.Request) []string {
	return ai.FieldsSent(req)
}

// Stream runs an AI task and streams the answer to the page.
func (a AI) Stream(ctx context.Context, task string, req model.Request, resp model.Response, extra string, out *mygo.Channel[string]) error {
	return a.StreamTo(ctx, task, req, resp, extra, out.Send)
}

// StreamTo runs an AI task and gives every piece of the answer to fn, as
// it comes. The native window uses it, so the text appears while the model
// writes it.
func (a AI) StreamTo(ctx context.Context, task string, req model.Request, resp model.Response, extra string, fn func(string) error) error {
	cfg := a.App.store.LoadConfig().AI
	if !cfg.Enabled {
		return errors.New("AI 已在设置里关闭")
	}
	key := a.key()
	if cfg.Provider != ai.ProviderOllama && key == "" {
		return errors.New("没有 API Key：在设置里填一个，或存进系统钥匙串")
	}
	system := ai.Template(a.App.store.Root(), task)
	if system == "" {
		return fmt.Errorf("不认识的 AI 任务 %q", task)
	}
	env := a.App.currentEnv()
	secrets := a.App.store.LoadSecrets(env)
	if env != "" {
		if e, err := a.App.store.LoadEnvironment(env); err == nil {
			for k, v := range e.Variables {
				secrets[k] = v
			}
		}
	}
	redact := cfg.Redact || a.App.store.LoadConfig().Redact

	var user string
	switch task {
	case "docs":
		user = ai.RequestText(req, &resp, secrets, redact)
	case "assertions":
		user = ai.RequestText(req, &resp, secrets, redact)
	case "explain":
		user = ai.RequestText(req, &resp, secrets, redact)
	case "mockdata":
		user = "Fill this body with realistic mock values.\n\n" + req.Body.Content
	case "edit":
		user = extra
	case "openapi":
		user = extra
	default:
		user = extra
	}
	if redact {
		user = ai.Redact(user, secrets)
	}

	provider := ai.New(cfg.Provider)
	chat := ai.ChatRequest{
		System:   system,
		User:     user,
		Model:    cfg.Model,
		APIKey:   key,
		BaseURL:  cfg.BaseURL,
		Provider: cfg.Provider,
	}
	return provider.Stream(ctx, chat, func(text string) error {
		return fn(text)
	})
}

// SuggestAssertions asks the model for assertions and returns them parsed.
func (a AI) SuggestAssertions(ctx context.Context, req model.Request, resp model.Response) ([]model.Assertion, error) {
	cfg := a.App.store.LoadConfig().AI
	if !cfg.Enabled {
		return nil, errors.New("AI 已在设置里关闭")
	}
	key := a.key()
	if cfg.Provider != ai.ProviderOllama && key == "" {
		return nil, errors.New("没有 API Key：在设置里填一个，或存进系统钥匙串")
	}
	env := a.App.currentEnv()
	secrets := a.App.store.LoadSecrets(env)
	user := ai.RequestText(req, &resp, secrets, cfg.Redact || a.App.store.LoadConfig().Redact)
	provider := ai.New(cfg.Provider)
	var out strings.Builder
	err := provider.Stream(ctx, ai.ChatRequest{
		System:   ai.Template(a.App.store.Root(), "assertions"),
		User:     user,
		Model:    cfg.Model,
		APIKey:   key,
		BaseURL:  cfg.BaseURL,
		Provider: cfg.Provider,
	}, func(text string) error {
		out.WriteString(text)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return parseAssertions(out.String())
}

func parseAssertions(text string) ([]model.Assertion, error) {
	text = strings.TrimSpace(text)
	start := strings.Index(text, "[")
	end := strings.LastIndex(text, "]")
	if start < 0 || end < start {
		return nil, errors.New("模型没有给出断言列表")
	}
	var raw []struct {
		Type     string `json:"type"`
		Operator string `json:"operator"`
		Path     string `json:"path"`
		Value    string `json:"value"`
		Name     string `json:"name"`
	}
	if err := json.Unmarshal([]byte(text[start:end+1]), &raw); err != nil {
		return nil, fmt.Errorf("读不懂模型的断言：%w", err)
	}
	out := make([]model.Assertion, 0, len(raw))
	for _, r := range raw {
		out = append(out, model.Assertion{
			Type:     r.Type,
			Operator: r.Operator,
			Path:     r.Path,
			Value:    r.Value,
			Name:     r.Name,
			Enabled:  true,
		})
	}
	return out, nil
}
