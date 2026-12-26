package ai

import (
	"strings"
	"testing"

	"mowen/internal/model"
)

func TestIsSensitiveCoversTheUsualNames(t *testing.T) {
	for _, name := range []string{"Authorization", "cookie", "X-API-Key", "access_token", "my-secret", "Password"} {
		if !IsSensitive(name) {
			t.Errorf("%s should be sensitive", name)
		}
	}
	for _, name := range []string{"Accept", "Content-Type", "X-Request-Id"} {
		if IsSensitive(name) {
			t.Errorf("%s should not be sensitive", name)
		}
	}
}

func TestRedactRequestHidesTheSecrets(t *testing.T) {
	req := model.Request{
		Method: "GET",
		URL:    "https://api.example.com/me",
		Headers: []model.KeyValue{
			{Key: "Authorization", Value: "Bearer abc123", Enabled: true},
			{Key: "Cookie", Value: "sid=xyz", Enabled: true},
			{Key: "Accept", Value: "application/json", Enabled: true},
		},
		Auth: model.Auth{Type: model.AuthBearer, Token: "tok-secret"},
	}
	out := RedactRequest(req, nil)
	if out.Headers[0].Value != "«hidden»" || out.Headers[1].Value != "«hidden»" {
		t.Fatalf("the sensitive headers were not hidden: %+v", out.Headers)
	}
	if out.Headers[2].Value != "application/json" {
		t.Fatalf("a harmless header was hidden: %+v", out.Headers)
	}
	if out.Auth.Token != "«hidden»" {
		t.Fatalf("the token was not hidden: %+v", out.Auth)
	}
}

func TestRequestTextHidesTheSecretsOfTheResponse(t *testing.T) {
	req := model.Request{Method: "GET", URL: "https://api.example.com/me"}
	resp := &model.Response{
		Status:    200,
		Body:      `{"ok":true}`,
		Headers:   map[string][]string{"Set-Cookie": {"sid=abc"}, "Content-Type": {"application/json"}},
		DurationMS: 10,
	}
	text := RequestText(req, resp, map[string]string{"token": "s3cr3t"}, true)
	if strings.Contains(text, "s3cr3t") {
		t.Fatalf("the secret value was sent:\n%s", text)
	}
	if strings.Contains(text, "sid=abc") {
		t.Fatalf("the response cookie was sent:\n%s", text)
	}
	if !strings.Contains(text, "application/json") {
		t.Fatalf("the harmless header was dropped:\n%s", text)
	}
}

func TestRedactKeepsTheTextWhenTheSecretIsTooShort(t *testing.T) {
	text := Redact("the value is ab", map[string]string{"key": "ab"})
	if text != "the value is ab" {
		t.Fatalf("a short value was replaced: %s", text)
	}
}

func TestFieldsSentListsWhatGoesToTheModel(t *testing.T) {
	req := model.Request{
		Method:  "POST",
		URL:     "https://api.example.com/me",
		Params:  []model.KeyValue{{Key: "a", Value: "1", Enabled: true}},
		Headers: []model.KeyValue{{Key: "Accept", Value: "*/*", Enabled: true}},
		Body:    model.Body{Type: model.BodyJSON, Content: "{}"},
		Auth:    model.Auth{Type: model.AuthBearer, Token: "x"},
	}
	fields := FieldsSent(req)
	want := map[string]bool{"method": false, "url": false, "query parameters": false, "headers": false, "body": false, "credentials": false}
	for _, f := range fields {
		if _, ok := want[f]; ok {
			want[f] = true
		}
	}
	for f, found := range want {
		if !found {
			t.Errorf("the field %q was not listed: %v", f, fields)
		}
	}
}
