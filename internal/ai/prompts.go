package ai

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"mowen/internal/model"
)

//go:embed templates/*.md
var templates embed.FS

// Template returns the prompt named, from the workspace when it has one, and
// from the built in copy otherwise. The user may edit the workspace copy.
func Template(workspace, name string) string {
	if workspace != "" {
		path := filepath.Join(workspace, "prompts", name+".md")
		if data, err := os.ReadFile(path); err == nil {
			return string(data)
		}
	}
	data, err := templates.ReadFile("templates/" + name + ".md")
	if err != nil {
		return ""
	}
	return string(data)
}

// ListTemplates returns the names of the available prompts.
func ListTemplates() []string {
	entries, err := templates.ReadDir("templates")
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		out = append(out, strings.TrimSuffix(e.Name(), ".md"))
	}
	sort.Strings(out)
	return out
}

// sensitiveWords are the names whose value is never sent to a model.
var sensitiveWords = []string{"authorization", "cookie", "set-cookie", "key", "token", "secret", "password", "passwd", "credential", "session"}

// IsSensitive tells whether a header or a field name holds a secret.
func IsSensitive(name string) bool {
	lower := strings.ToLower(name)
	for _, w := range sensitiveWords {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// Redact hides the secret values in a text.
func Redact(text string, secrets map[string]string) string {
	for name, value := range secrets {
		if len(value) < 4 {
			continue
		}
		text = strings.ReplaceAll(text, value, "«"+name+"»")
	}
	return text
}

// RedactRequest hides the secrets of a request: the sensitive headers, the
// credentials, and the values of the secret variables.
func RedactRequest(req model.Request, secrets map[string]string) model.Request {
	out := req
	out.Headers = nil
	for _, h := range req.Headers {
		if h.Enabled && IsSensitive(h.Key) {
			h.Value = "«hidden»"
		}
		out.Headers = append(out.Headers, h)
	}
	if IsSensitive("password") && out.Auth.Password != "" {
		out.Auth.Password = "«hidden»"
	}
	if out.Auth.Type == model.AuthBearer && out.Auth.Token != "" {
		out.Auth.Token = "«hidden»"
	}
	if out.Auth.Type == model.AuthAPIKey && IsSensitive(out.Auth.Key) && out.Auth.Value != "" {
		out.Auth.Value = "«hidden»"
	}
	return out
}

// FieldsSent lists the parts of a request that go to the model, so the user
// can see them before sending.
func FieldsSent(req model.Request) []string {
	var out []string
	out = append(out, "method", "url")
	if len(req.Params) > 0 {
		out = append(out, "query parameters")
	}
	if len(req.Headers) > 0 {
		out = append(out, "headers")
	}
	if req.Body.Type != "" && req.Body.Type != model.BodyNone {
		out = append(out, "body")
	}
	if req.Auth.Type != "" && req.Auth.Type != model.AuthNone {
		out = append(out, "credentials")
	}
	return out
}

// RequestText renders a request and its response as text for a prompt.
// When redact is on, the sensitive headers and the credentials are hidden.
func RequestText(req model.Request, resp *model.Response, secrets map[string]string, redact bool) string {
	if redact {
		req = RedactRequest(req, secrets)
	}
	var b strings.Builder
	b.WriteString("### Request\n")
	fmt.Fprintf(&b, "Method: %s\n", req.Method)
	fmt.Fprintf(&b, "URL: %s\n", req.URL)
	if len(req.Params) > 0 {
		b.WriteString("Query parameters:\n")
		for _, p := range req.Params {
			fmt.Fprintf(&b, "- %s: %s\n", p.Key, p.Value)
		}
	}
	if len(req.Headers) > 0 {
		b.WriteString("Headers:\n")
		for _, h := range req.Headers {
			fmt.Fprintf(&b, "- %s: %s\n", h.Key, h.Value)
		}
	}
	if req.Body.Type != "" && req.Body.Type != model.BodyNone {
		fmt.Fprintf(&b, "Body (%s):\n%s\n", req.Body.Type, req.Body.Content)
	}
	if resp != nil {
		b.WriteString("\n### Response\n")
		fmt.Fprintf(&b, "Status: %d %s\n", resp.Status, resp.StatusText)
		fmt.Fprintf(&b, "Time: %d ms\n", resp.DurationMS)
		b.WriteString("Headers:\n")
		keys := make([]string, 0, len(resp.Headers))
		for k := range resp.Headers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			value := strings.Join(resp.Headers[k], ", ")
			if redact && IsSensitive(k) {
				value = "«hidden»"
			}
			fmt.Fprintf(&b, "- %s: %s\n", k, value)
		}
		fmt.Fprintf(&b, "Body:\n%s\n", resp.Body)
	}
	return Redact(b.String(), secrets)
}
