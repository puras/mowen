package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mowen/internal/model"
)

// TestAcceptanceM0WorkspaceIsPlainJSON walks the whole product the way the
// page does: a fresh workspace, the seed, the tree, the environments, a
// request sent over HTTP with its assertions, the history, the runner with
// its scripts and runtime variables, the import and export, and the AI
// being off. Every step checks what the user would see.
func TestAcceptanceM0WorkspaceIsPlainJSON(t *testing.T) {
	a := newApp(t)
	if err := a.store.Seed(); err != nil {
		t.Fatalf("写入示例失败：%v", err)
	}

	// The workspace is made of files a person can read.
	for _, path := range []string{
		filepath.Join("collections", "示例", "collection.json"),
		filepath.Join("collections", "示例", "用户", "用户列表.json"),
		filepath.Join("environments", "demo.json"),
	} {
		data, err := os.ReadFile(filepath.Join(a.store.Root(), path))
		if err != nil {
			t.Fatalf("读不了 %s：%v", path, err)
		}
		var any map[string]any
		if err := json.Unmarshal(data, &any); err != nil {
			t.Fatalf("%s 不是 JSON：%v", path, err)
		}
	}
}

func TestAcceptanceM1SendShowsTheResponseAndTheAssertions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":7,"name":"莫问"}`))
	}))
	defer srv.Close()

	a := newApp(t)
	req := model.Request{
		Name:   "新建用户",
		Method: "POST",
		URL:    srv.URL + "/users",
		Body:   model.Body{Type: model.BodyJSON, Content: `{"name":"莫问"}`},
		Assertions: []model.Assertion{
			{Type: model.AssertStatus, Operator: "eq", Value: "201", Enabled: true},
			{Type: model.AssertJSONPath, Operator: "eq", Path: "$.id", Value: "7", Enabled: true},
			{Type: model.AssertContains, Value: "莫问", Enabled: true},
		},
	}
	result, err := (HTTP{App: a}).Send(context.Background(), req)
	if err != nil {
		t.Fatalf("发送失败：%v", err)
	}
	if result.Response.Status != 201 {
		t.Fatalf("状态码不对：%d", result.Response.Status)
	}
	if !strings.Contains(result.Response.Body, "莫问") {
		t.Fatalf("响应体不对：%s", result.Response.Body)
	}
	if len(result.Assertions) != 3 {
		t.Fatalf("断言条数不对：%d", len(result.Assertions))
	}
	for _, r := range result.Assertions {
		if !r.Passed {
			t.Fatalf("断言没通过：%+v", r)
		}
	}
	// The history keeps the request that was sent.
	items := (History{App: a}).List()
	if len(items) != 1 || items[0].Status != 201 || !items[0].OK {
		t.Fatalf("历史记录不对：%+v", items)
	}
}

func TestAcceptanceM2EnvironmentSwitchChangesWhatIsSent(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query().Get("host")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	a := newApp(t)
	envs := Environments{App: a}
	for _, host := range []string{"one.example.com", "two.example.com"} {
		if err := envs.Save(model.Environment{Name: host, Variables: map[string]string{"host": host}}); err != nil {
			t.Fatalf("保存环境失败：%v", err)
		}
		if err := envs.Use(host); err != nil {
			t.Fatalf("切换环境失败：%v", err)
		}
		req := model.Request{
			Method: "GET",
			URL:    srv.URL + "/ping",
			Params: []model.KeyValue{{Key: "host", Value: "{{host}}", Enabled: true}},
		}
		if _, err := (HTTP{App: a}).Send(context.Background(), req); err != nil {
			t.Fatalf("发送失败：%v", err)
		}
		if got != host {
			t.Fatalf("环境变量没生效：发出的是 %q，应该是 %q", got, host)
		}
	}
}

func TestAcceptanceM3RunnerRunsTheCollectionWithItsScripts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/first":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"42"}`))
		case "/second":
			if r.URL.Query().Get("id") != "42" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	a := newApp(t)
	requests := Requests{App: a}
	if err := a.store.CreateCollection("验收"); err != nil {
		t.Fatalf("新建集合失败：%v", err)
	}
	first, err := requests.New("验收", "", "先")
	if err != nil {
		t.Fatalf("新建请求失败：%v", err)
	}
	first.URL = srv.URL + "/first"
	first.PostScript = `setVar("id", json.id)`
	if err := requests.Save("验收", "先.json", first); err != nil {
		t.Fatalf("保存请求失败：%v", err)
	}
	second, err := requests.New("验收", "", "后")
	if err != nil {
		t.Fatalf("新建请求失败：%v", err)
	}
	second.URL = srv.URL + "/second?id={{id}}"
	second.Assertions = []model.Assertion{{Type: model.AssertStatus, Operator: "eq", Value: "200", Enabled: true}}
	if err := requests.Save("验收", "后.json", second); err != nil {
		t.Fatalf("保存请求失败：%v", err)
	}

	report, err := (RunnerService{App: a}).Run(context.Background(), "验收", "")
	if err != nil {
		t.Fatalf("跑集合失败：%v", err)
	}
	if report.Total != 2 || report.Passed != 2 || report.Failed != 0 {
		t.Fatalf("报告不对：%+v", report)
	}
	md := (RunnerService{App: a}).ReportMarkdown(report)
	if !strings.Contains(md, "运行报告") || !strings.Contains(md, "✅") {
		t.Fatalf("Markdown 报告不对：\n%s", md)
	}
}

func TestAcceptanceM4ImportAndExportKeepTheSecretsOut(t *testing.T) {
	a := newApp(t)
	if err := a.store.CreateCollection("导入导出"); err != nil {
		t.Fatalf("新建集合失败：%v", err)
	}
	ie := ImportExport{App: a}

	curl := `curl 'https://api.example.com/users?page=1' -H 'Authorization: Bearer topsecret' -H 'Accept: application/json' --data-raw '{"name":"莫问"}'`
	req, err := ie.ImportCurl(curl)
	if err != nil {
		t.Fatalf("导入 cURL 失败：%v", err)
	}
	if req.Method != "POST" || req.URL != "https://api.example.com/users?page=1" {
		t.Fatalf("导入的请求不对：%+v", req)
	}
	if err := a.store.SaveRequest("导入导出", "导入的.json", req); err != nil {
		t.Fatalf("保存失败：%v", err)
	}

	har := `{"log":{"entries":[{"request":{"method":"GET","url":"https://api.example.com/a","headers":[],"queryString":[],"postData":{}}}]}}`
	harReqs, err := ie.ImportHAR(har)
	if err != nil || len(harReqs) != 1 {
		t.Fatalf("导入 HAR 失败：%v %+v", err, harReqs)
	}

	doc := `{"openapi":"3.0.3","servers":[{"url":"https://api.example.com"}],
		"paths":{"/users":{"get":{"summary":"列出用户","responses":{}}}}}`
	docReqs, err := ie.ImportOpenAPI(doc)
	if err != nil || len(docReqs) != 1 {
		t.Fatalf("导入 OpenAPI 失败：%v %+v", err, docReqs)
	}
	if docReqs[0].URL != "https://api.example.com/users" {
		t.Fatalf("OpenAPI 导入的 URL 不对：%s", docReqs[0].URL)
	}

	// The export never carries a secret.
	collection, err := ie.ExportCollection("导入导出")
	if err != nil {
		t.Fatalf("导出集合失败：%v", err)
	}
	if strings.Contains(collection, "topsecret") {
		t.Fatalf("导出的集合里带着密钥：%s", collection)
	}

	openapi, err := ie.ExportOpenAPI("导入导出")
	if err != nil {
		t.Fatalf("导出 OpenAPI 失败：%v", err)
	}
	if !strings.Contains(openapi, "/users") {
		t.Fatalf("OpenAPI 导出不对：%s", openapi)
	}

	markdown, err := ie.ExportMarkdown("导入导出")
	if err != nil {
		t.Fatalf("导出 Markdown 失败：%v", err)
	}
	if !strings.Contains(markdown, "POST") || !strings.Contains(markdown, "https://api.example.com/users?page=1") {
		t.Fatalf("Markdown 导出不对：%s", markdown)
	}
}

func TestAcceptanceM4TheAIStaysOffUntilItIsNeeded(t *testing.T) {
	a := newApp(t)
	cfg := a.store.LoadConfig()
	cfg.AI.Enabled = false
	if err := a.store.SaveConfig(cfg); err != nil {
		t.Fatalf("保存配置失败：%v", err)
	}
	err := (AI{App: a}).Stream(context.Background(), "docs", model.Request{}, model.Response{}, "", nil)
	if err == nil || !strings.Contains(err.Error(), "关闭") {
		t.Fatalf("AI 关着时的文案不对：%v", err)
	}
	// The page hides the AI buttons when it is off.
	if (AI{App: a}).Status().Enabled {
		t.Fatal("AI 应该是关着的")
	}
	// The fields the page shows before sending anything to a model.
	fields := (AI{App: a}).SentFields(model.Request{
		Method:  "GET",
		URL:     "https://api.example.com/users",
		Headers: []model.KeyValue{{Key: "Authorization", Value: "Bearer topsecret"}},
	})
	if len(fields) == 0 {
		t.Fatal("没有列出要发给模型的字段")
	}
}
