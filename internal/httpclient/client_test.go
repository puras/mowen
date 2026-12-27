package httpclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mowen/internal/model"
	"mowen/internal/vars"
)

func scope() vars.Scope {
	return vars.Scope{
		Global:      map[string]string{},
		Collection:  map[string]string{},
		Environment: map[string]string{"host": "example.com"},
		Runtime:     map[string]string{},
	}
}

func TestSendResolvesVariablesAndHeaders(t *testing.T) {
	var gotAuth string
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("X-Token")
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	req := model.Request{
		Method:  "GET",
		URL:     srv.URL + "/ping?a={{missing}}",
		Headers: []model.KeyValue{{Key: "X-Token", Value: "{{token}}", Enabled: true}},
	}
	sc := scope()
	sc.Environment["token"] = "abc"
	result, err := Send(context.Background(), req, sc, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Response.Status != 200 {
		t.Fatalf("unexpected status %d", result.Response.Status)
	}
	if gotAuth != "abc" {
		t.Fatalf("the header was not resolved: %q", gotAuth)
	}
	if !strings.Contains(gotQuery, "a=%7B%7Bmissing%7D%7D") {
		t.Fatalf("the unknown variable was not left alone: %q", gotQuery)
	}
	if len(result.Missing) != 1 || result.Missing[0] != "missing" {
		t.Fatalf("unexpected missing variables: %v", result.Missing)
	}
}

// TestSendSaysWhichVariableIsNotDefined checks that an address whose
// variable is not defined says which one, instead of a mistake about
// the scheme of the address.
func TestSendSaysWhichVariableIsNotDefined(t *testing.T) {
	req := model.Request{Method: "GET", URL: "{{url_prefix}}/identity/users"}
	_, err := Send(context.Background(), req, scope(), DefaultOptions())
	var undef *ErrUndefined
	if !errors.As(err, &undef) {
		t.Fatalf("没有说变量没有定义：%v", err)
	}
	if len(undef.Names) != 1 || undef.Names[0] != "url_prefix" {
		t.Fatalf("说的变量不对：%v", undef.Names)
	}
}

func TestSendFollowsRedirectsByDefaultAndStopsWhenAsked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/from" {
			http.Redirect(w, r, "/to", http.StatusFound)
			return
		}
		w.Write([]byte("arrived"))
	}))
	defer srv.Close()

	req := model.Request{Method: "GET", URL: srv.URL + "/from"}
	result, err := Send(context.Background(), req, scope(), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Response.Status != 200 || !strings.Contains(result.Response.Body, "arrived") {
		t.Fatalf("the redirect was not followed: %d %q", result.Response.Status, result.Response.Body)
	}

	no := false
	req.FollowRedirects = &no
	result, err = Send(context.Background(), req, scope(), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Response.Status != 302 {
		t.Fatalf("the redirect was followed anyway: %d", result.Response.Status)
	}
}

func TestSendPostsMultipartForm(t *testing.T) {
	var contentType string
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		data := make([]byte, 1024)
		n, _ := r.Body.Read(data)
		body = string(data[:n])
	}))
	defer srv.Close()

	req := model.Request{
		Method: "POST",
		URL:    srv.URL + "/upload",
		Body: model.Body{Type: model.BodyForm, Form: []model.KeyValue{
			{Key: "name", Value: "mowen", Enabled: true},
		}},
	}
	result, err := Send(context.Background(), req, scope(), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Response.Error != "" {
		t.Fatalf("the request failed: %s", result.Response.Error)
	}
	if !strings.HasPrefix(contentType, "multipart/form-data") {
		t.Fatalf("unexpected content type: %s", contentType)
	}
	if !strings.Contains(body, "mowen") {
		t.Fatalf("the form is not in the body: %q", body)
	}
}

func TestSendPostsURLEncodedForm(t *testing.T) {
	var contentType string
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		data, _ := io.ReadAll(r.Body)
		body = string(data)
	}))
	defer srv.Close()

	req := model.Request{
		Method: "POST",
		URL:    srv.URL + "/login",
		Body: model.Body{Type: model.BodyURLEncoded, Form: []model.KeyValue{
			{Key: "user", Value: "mo wen", Enabled: true},
			{Key: "off", Value: "x", Enabled: false},
		}},
	}
	result, err := Send(context.Background(), req, scope(), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Response.Error != "" {
		t.Fatalf("the request failed: %s", result.Response.Error)
	}
	if contentType != "application/x-www-form-urlencoded" {
		t.Fatalf("unexpected content type: %s", contentType)
	}
	if body != "user=mo+wen" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestSendPostsGraphQLBody(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		body = string(data)
	}))
	defer srv.Close()

	req := model.Request{
		Method: "POST",
		URL:    srv.URL + "/graphql",
		Body: model.Body{Type: model.BodyGraphQL,
			GraphQL:   "query { user { id } }",
			Variables: `{"id":7}`,
		},
	}
	result, err := Send(context.Background(), req, scope(), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Response.Error != "" {
		t.Fatalf("the request failed: %s", result.Response.Error)
	}
	if !strings.Contains(body, `"query":"query { user { id } }"`) {
		t.Fatalf("unexpected body: %s", body)
	}
	if !strings.Contains(body, `"variables":{"id":7}`) {
		t.Fatalf("the variables were not sent as JSON: %s", body)
	}
}

func TestSendKeepsBinaryResponses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write([]byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01})
	}))
	defer srv.Close()

	req := model.Request{Method: "GET", URL: srv.URL + "/logo.png"}
	result, err := Send(context.Background(), req, scope(), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Response.BodyBase64 == "" {
		t.Fatal("the binary body was not kept as base64")
	}
}

func TestScriptsSetRuntimeVariables(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":42}`))
	}))
	defer srv.Close()

	req := model.Request{
		Method:    "GET",
		URL:       srv.URL + "/thing",
		PreScript: `setVar("stage", "pre");`,
		PostScript: `setVar("id", json.id);`,
	}
	sc := scope()
	result, err := Send(context.Background(), req, sc, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Response.Error != "" {
		t.Fatalf("the request failed: %s", result.Response.Error)
	}
	if sc.Runtime["stage"] != "pre" {
		t.Fatalf("the pre-script did not run: %v", sc.Runtime)
	}
	if sc.Runtime["id"] != "42" {
		t.Fatalf("the post-script did not run: %v", sc.Runtime)
	}
}

func TestRequestTimeoutIsApplied(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
		w.Write([]byte("late"))
	}))
	defer srv.Close()

	req := model.Request{Method: "GET", URL: srv.URL, TimeoutMS: 80}
	opts := DefaultOptions()
	opts.Timeout = 10 * time.Second
	result, err := Send(context.Background(), req, scope(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Response.Error == "" {
		t.Fatalf("the request should have timed out: %+v", result.Response)
	}
	if result.Response.Status != 0 {
		t.Fatalf("unexpected status: %d", result.Response.Status)
	}
}

func TestBadPreScriptStopsTheRequest(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	req := model.Request{Method: "GET", URL: srv.URL, PreScript: `this is not javascript(`}
	result, err := Send(context.Background(), req, scope(), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("the request was sent despite the broken script")
	}
	if !strings.Contains(result.Response.Error, "前置脚本") {
		t.Fatalf("unexpected error: %s", result.Response.Error)
	}
}
