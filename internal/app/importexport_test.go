package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mowen/internal/model"
	"mowen/internal/store"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	root := t.TempDir()
	s := store.New(root)
	if err := s.Open(root); err != nil {
		t.Fatal(err)
	}
	app := New()
	app.store = s
	return app
}

func TestImportCurlReadsMethodURLAndBody(t *testing.T) {
	ie := ImportExport{App: newTestApp(t)}
	req, err := ie.ImportCurl(`curl -X POST https://api.example.com/users -H 'Content-Type: application/json' -d '{"name":"mo"}'`)
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "POST" {
		t.Fatalf("unexpected method: %s", req.Method)
	}
	if req.URL != "https://api.example.com/users" {
		t.Fatalf("unexpected url: %s", req.URL)
	}
	if req.Body.Type != model.BodyJSON {
		t.Fatalf("unexpected body type: %s", req.Body.Type)
	}
	if !strings.Contains(req.Body.Content, `"name"`) {
		t.Fatalf("unexpected body: %s", req.Body.Content)
	}
}

func TestImportCurlWithDataAndNoMethodIsAPost(t *testing.T) {
	ie := ImportExport{App: newTestApp(t)}
	req, err := ie.ImportCurl(`curl https://api.example.com/users --data-raw '{"name":"mo"}'`)
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "POST" {
		t.Fatalf("unexpected method: %s", req.Method)
	}
	// An explicit method wins over the guess.
	req, err = ie.ImportCurl(`curl -X PUT https://api.example.com/users -d '{"name":"mo"}'`)
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "PUT" {
		t.Fatalf("unexpected method: %s", req.Method)
	}
}

func TestImportCurlReadsFormEncodedBody(t *testing.T) {
	ie := ImportExport{App: newTestApp(t)}
	req, err := ie.ImportCurl(`curl https://api.example.com/login -H 'Content-Type: application/x-www-form-urlencoded' -d 'user=mo&pass=secret'`)
	if err != nil {
		t.Fatal(err)
	}
	if req.Body.Type != model.BodyURLEncoded {
		t.Fatalf("unexpected body type: %s", req.Body.Type)
	}
	if len(req.Body.Form) != 2 {
		t.Fatalf("unexpected form: %+v", req.Body.Form)
	}
}

func TestImportHARReadsEveryEntry(t *testing.T) {
	ie := ImportExport{App: newTestApp(t)}
	har := `{"log":{"entries":[
		{"request":{"method":"GET","url":"https://api.example.com/a","headers":[{"name":"Accept","value":"application/json"}],"queryString":[],"postData":{}}},
		{"request":{"method":"POST","url":"https://api.example.com/b","headers":[],"queryString":[{"name":"x","value":"1"}],"postData":{"mimeType":"application/json","text":"{\"a\":1}"}}}
	]}}`
	reqs, err := ie.ImportHAR(har)
	if err != nil {
		t.Fatal(err)
	}
	if len(reqs) != 2 {
		t.Fatalf("unexpected count: %d", len(reqs))
	}
	if reqs[1].Method != "POST" || reqs[1].Body.Type != model.BodyJSON {
		t.Fatalf("unexpected request: %+v", reqs[1])
	}
}

func TestImportOpenAPIReadsPathsAndBody(t *testing.T) {
	ie := ImportExport{App: newTestApp(t)}
	doc := `{"openapi":"3.0.3","servers":[{"url":"https://api.example.com"}],
		"paths":{"/users":{"get":{"summary":"列出用户","responses":{}}},
			"/users/new":{"post":{"summary":"新建用户","requestBody":{"content":{"application/json":{"example":{"name":"mo"}}}}}}}}`
	reqs, err := ie.ImportOpenAPI(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(reqs) != 2 {
		t.Fatalf("unexpected count: %d", len(reqs))
	}
	if reqs[0].URL != "https://api.example.com/users" {
		t.Fatalf("unexpected url: %s", reqs[0].URL)
	}
	if !strings.Contains(reqs[1].Body.Content, "name") {
		t.Fatalf("unexpected body: %s", reqs[1].Body.Content)
	}
}

func TestExportCollectionStripsSecrets(t *testing.T) {
	app := newTestApp(t)
	if err := app.store.CreateCollection("demo"); err != nil {
		t.Fatal(err)
	}
	req := model.Request{
		Name:   "登录",
		Method: "POST",
		URL:    "https://api.example.com/login",
		Auth:   model.Auth{Type: model.AuthBearer, Token: "super-secret-token"},
		Headers: []model.KeyValue{
			{Key: "Authorization", Value: "Bearer abc", Enabled: true},
			{Key: "Accept", Value: "application/json", Enabled: true},
		},
	}
	if err := app.store.SaveRequest("demo", "登录.json", req); err != nil {
		t.Fatal(err)
	}
	ie := ImportExport{App: app}
	out, err := ie.ExportCollection("demo")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "super-secret-token") {
		t.Fatalf("the export kept the token:\n%s", out)
	}
	if strings.Contains(out, "Bearer abc") {
		t.Fatalf("the export kept the authorization header:\n%s", out)
	}
	if !strings.Contains(out, "application/json") {
		t.Fatalf("the export dropped a harmless header:\n%s", out)
	}
}

func TestExportMarkdownListsRequests(t *testing.T) {
	app := newTestApp(t)
	if err := app.store.CreateCollection("demo"); err != nil {
		t.Fatal(err)
	}
	req := model.Request{Name: "用户列表", Method: "GET", URL: "https://api.example.com/users"}
	if err := app.store.SaveRequest("demo", "用户列表.json", req); err != nil {
		t.Fatal(err)
	}
	ie := ImportExport{App: app}
	out, err := ie.ExportMarkdown("demo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "用户列表") || !strings.Contains(out, "GET") {
		t.Fatalf("unexpected markdown:\n%s", out)
	}
}

func TestWriteDocKeepsTheName(t *testing.T) {
	app := newTestApp(t)
	ie := ImportExport{App: app}
	path, err := ie.WriteDoc("接口说明", "# 标题\n")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Ext(path) != ".md" {
		t.Fatalf("unexpected path: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "# 标题\n" {
		t.Fatalf("unexpected content: %s", data)
	}
}
