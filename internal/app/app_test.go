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

// newApp returns an app with a fresh workspace in a temporary directory.
func newApp(t *testing.T) *App {
	t.Helper()
	root := t.TempDir()
	a := New()
	if err := a.store.Open(root); err != nil {
		t.Fatalf("打开工作区失败：%v", err)
	}
	return a
}

// TestCreateMakesAnEmptyWorkspace checks that a new workspace is empty,
// and that the app does not write over what is already there.
func TestCreateMakesAnEmptyWorkspace(t *testing.T) {
	a := New()
	w := Workspace{App: a}
	dir := filepath.Join(t.TempDir(), "新工作区")
	if err := w.Create(dir, false); err != nil {
		t.Fatalf("建工作区失败：%v", err)
	}
	collections := filepath.Join(dir, "collections")
	entries, err := os.ReadDir(collections)
	if err != nil {
		t.Fatalf("工作区没有建好：%v", err)
	}
	if len(entries) != 0 {
		t.Errorf("新工作区里不该有东西：%v", entries)
	}

	// A folder that has something in it is not written over.
	other := filepath.Join(t.TempDir(), "别的文件夹")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatalf("建目录失败：%v", err)
	}
	if err := os.WriteFile(filepath.Join(other, "有的东西"), []byte("x"), 0o644); err != nil {
		t.Fatalf("写文件失败：%v", err)
	}
	if err := w.Create(other, false); err == nil {
		t.Error("往有东西的目录里建工作区，应该拦下来")
	}

	// A folder that holds a workspace already is opened, not made again.
	again := filepath.Join(t.TempDir(), "已有工作区")
	if err := w.Create(again, false); err != nil {
		t.Fatalf("建工作区失败：%v", err)
	}
	if err := w.Create(again, false); err != nil {
		t.Errorf("已有的工作区该能再打开：%v", err)
	}
	if !w.IsWorkspace(again) {
		t.Error("这该是一个工作区")
	}
}

// TestOpeningAWorkspaceLeavesItEmpty checks that opening a workspace
// never puts the sample in it: the sample is only written when the
// user asks for it.
func TestOpeningAWorkspaceLeavesItEmpty(t *testing.T) {
	a := New()
	w := Workspace{App: a}
	path := filepath.Join(t.TempDir(), "空工作区")
	if err := w.Open(path); err != nil {
		t.Fatalf("打开工作区失败：%v", err)
	}
	if cols := w.Collections(); len(cols) != 0 {
		t.Errorf("打开工作区不该塞示例集合：%v", cols)
	}
	if envs := w.App.store.ListEnvironments(); len(envs) != 0 {
		t.Errorf("打开工作区不该塞示例环境：%v", envs)
	}

	// And opening it again, the next time the app starts, changes
	// nothing either.
	if err := w.Open(path); err != nil {
		t.Fatalf("再打开一次失败：%v", err)
	}
	if cols := w.Collections(); len(cols) != 0 {
		t.Errorf("再打开一次也不该塞示例集合：%v", cols)
	}
}

// TestHomePathPutsANewWorkspaceInTheHome checks where a new workspace
// goes when the user gives it a name.
func TestHomePathPutsANewWorkspaceInTheHome(t *testing.T) {
	a := New()
	w := Workspace{App: a}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("没有主目录：%v", err)
	}
	path, err := w.HomePath("mowen")
	if err != nil {
		t.Fatalf("算路径失败：%v", err)
	}
	if path != filepath.Join(home, "mowen") {
		t.Errorf("工作区该放在主目录里：%q", path)
	}
	// A full path is taken as it is.
	path, err = w.HomePath("/tmp/工作区")
	if err != nil {
		t.Fatalf("算路径失败：%v", err)
	}
	if path != "/tmp/工作区" {
		t.Errorf("全路径不该被改：%q", path)
	}
	if _, err := w.HomePath("  "); err == nil {
		t.Error("没有名字时该拦下来")
	}
}

func TestSeedCreatesTheSampleCollectionAndEnvironment(t *testing.T) {
	a := newApp(t)
	if err := a.store.Seed(); err != nil {
		t.Fatalf("写入示例失败：%v", err)
	}
	collections := Workspace{App: a}.Collections()
	if len(collections) != 1 || collections[0] != "示例" {
		t.Fatalf("示例集合没写出来：%v", collections)
	}
	envs := Environments{App: a}.List()
	if len(envs) != 1 || envs[0].Name != "demo" {
		t.Fatalf("示例环境没写出来：%v", envs)
	}
	if envs[0].Variables["baseUrl"] == "" {
		t.Fatalf("示例环境里没有 baseUrl：%v", envs[0].Variables)
	}
}

func TestSeedKeepsTheWorkspaceOfTheUser(t *testing.T) {
	a := newApp(t)
	if err := a.store.Seed(); err != nil {
		t.Fatalf("写入示例失败：%v", err)
	}
	// The user makes their own collection.
	if err := a.store.CreateCollection("我的"); err != nil {
		t.Fatalf("新建集合失败：%v", err)
	}
	if err := a.store.Seed(); err != nil {
		t.Fatalf("第二次写入示例失败：%v", err)
	}
	collections := Workspace{App: a}.Collections()
	if len(collections) != 2 {
		t.Fatalf("示例把用户的数据盖掉了：%v", collections)
	}
}

func TestTreeShowsTheFoldersAndTheRequests(t *testing.T) {
	a := newApp(t)
	if err := a.store.Seed(); err != nil {
		t.Fatalf("写入示例失败：%v", err)
	}
	tree, err := Workspace{App: a}.Tree("示例")
	if err != nil {
		t.Fatalf("读取集合树失败：%v", err)
	}
	var folders, requests int
	var walk func(nodes []model.TreeNode)
	walk = func(nodes []model.TreeNode) {
		for _, n := range nodes {
			switch n.Type {
			case model.NodeFolder:
				folders++
				walk(n.Children)
			case model.NodeRequest:
				requests++
			}
		}
	}
	walk(tree)
	if folders != 1 {
		t.Fatalf("示例里应该有 1 个文件夹，实际 %d 个", folders)
	}
	if requests != 3 {
		t.Fatalf("示例里应该有 3 个请求，实际 %d 个", requests)
	}
}

func TestCopyEntryMakesACopyOfTheRequest(t *testing.T) {
	a := newApp(t)
	if err := a.store.Seed(); err != nil {
		t.Fatalf("写入示例失败：%v", err)
	}
	path, err := Workspace{App: a}.CopyEntry("示例", "用户/用户列表.json", "")
	if err != nil {
		t.Fatalf("复制失败：%v", err)
	}
	if _, err := a.store.LoadRequest("示例", path); err != nil {
		t.Fatalf("复制出来的请求读不了：%v", err)
	}
	if path == "用户/用户列表.json" {
		t.Fatalf("副本和原件是同一个路径：%s", path)
	}
}

func TestEnvironmentSwitchChangesTheVariables(t *testing.T) {
	a := newApp(t)
	envs := Environments{App: a}
	if err := envs.Save(model.Environment{Name: "test", Variables: map[string]string{"host": "example.com"}}); err != nil {
		t.Fatalf("保存环境失败：%v", err)
	}
	if err := envs.Use("test"); err != nil {
		t.Fatalf("切换环境失败：%v", err)
	}
	if envs.Current() != "test" {
		t.Fatalf("环境没有切过去：%s", envs.Current())
	}
	if got := a.Scope().Environment["host"]; got != "example.com" {
		t.Fatalf("环境变量没进作用域：%q", got)
	}
}

// TestTheEnvironmentInUseIsRemembered checks that the environment in
// use is kept in the workspace: the app comes back with it, and the
// requests keep the same variables.
func TestTheEnvironmentInUseIsRemembered(t *testing.T) {
	root := t.TempDir()
	a := New()
	w := Workspace{App: a}
	if err := w.Create(root, false); err != nil {
		t.Fatalf("建工作区失败：%v", err)
	}
	envs := Environments{App: a}
	if err := envs.Save(model.Environment{Name: "MoTi", Variables: map[string]string{"url_prefix": "http://127.0.0.1"}}); err != nil {
		t.Fatalf("保存环境失败：%v", err)
	}
	if err := envs.Use("MoTi"); err != nil {
		t.Fatalf("切换环境失败：%v", err)
	}
	// The workspace keeps the environment in use.
	if got := a.store.LoadConfig().Env; got != "MoTi" {
		t.Fatalf("工作区没有记住环境：%q", got)
	}
	// The app comes back on the same workspace with it in use.
	b := New()
	if err := (Workspace{App: b}).Open(root); err != nil {
		t.Fatalf("打开工作区失败：%v", err)
	}
	if got := (Environments{App: b}).Current(); got != "MoTi" {
		t.Fatalf("重开之后环境没了：%q", got)
	}
	if got := b.Scope().Environment["url_prefix"]; got != "http://127.0.0.1" {
		t.Fatalf("重开之后变量没了：%q", got)
	}
}

// TestSendingSaysWhichVariableIsNotDefined checks that a request whose
// variables are not defined says which one, and where it would come
// from, instead of a mistake about the scheme of the address.
func TestSendingSaysWhichVariableIsNotDefined(t *testing.T) {
	a := newApp(t)
	envs := Environments{App: a}
	if err := envs.Save(model.Environment{Name: "MoTi", Variables: map[string]string{"host": "example.com"}}); err != nil {
		t.Fatalf("保存环境失败：%v", err)
	}
	if err := envs.Use("MoTi"); err != nil {
		t.Fatalf("切换环境失败：%v", err)
	}
	_, err := (HTTP{App: a}).Send(context.Background(), model.Request{
		Method: "GET",
		URL:    "{{url_prefix}}/identity/users",
	})
	if err == nil {
		t.Fatal("变量没有定义，该报错")
	}
	if !strings.Contains(err.Error(), "url_prefix") {
		t.Fatalf("报错没有说是哪个变量：%v", err)
	}
	if !strings.Contains(err.Error(), "MoTi") {
		t.Fatalf("报错没有说环境是哪个：%v", err)
	}
}

// TestDeletingTheEnvironmentInUseLeavesNoneInUse checks that the
// environment in use, gone, is not in use anymore, and that the
// workspace does not keep it either.
func TestDeletingTheEnvironmentInUseLeavesNoneInUse(t *testing.T) {
	a := newApp(t)
	envs := Environments{App: a}
	if err := envs.Save(model.Environment{Name: "MoTi", Variables: map[string]string{"host": "example.com"}}); err != nil {
		t.Fatalf("保存环境失败：%v", err)
	}
	if err := envs.Use("MoTi"); err != nil {
		t.Fatalf("切换环境失败：%v", err)
	}
	if err := envs.Delete("MoTi"); err != nil {
		t.Fatalf("删环境失败：%v", err)
	}
	if got := envs.Current(); got != "" {
		t.Fatalf("删掉了还在用：%q", got)
	}
	if got := a.store.LoadConfig().Env; got != "" {
		t.Fatalf("工作区还记着删掉的环境：%q", got)
	}
}

func TestSecretsStayOutOfTheEnvironmentFile(t *testing.T) {
	a := newApp(t)
	envs := Environments{App: a}
	if err := envs.Save(model.Environment{Name: "test", Variables: map[string]string{"host": "example.com"}}); err != nil {
		t.Fatalf("保存环境失败：%v", err)
	}
	if err := envs.SetSecret("test", "token", "s3cr3t"); err != nil {
		t.Fatalf("保存密钥失败：%v", err)
	}
	data, err := os.ReadFile(filepath.Join(a.store.Root(), "environments", "test.json"))
	if err != nil {
		t.Fatalf("读不了环境文件：%v", err)
	}
	if json.Valid(data) == false {
		t.Fatalf("环境文件不是 JSON：%s", data)
	}
	if strings.Contains(string(data), "s3cr3t") {
		t.Fatalf("密钥写进了环境文件：%s", data)
	}
	if envs.Secrets("test")["token"] != "••••••" {
		t.Fatalf("密钥没有藏起来：%v", envs.Secrets("test"))
	}
	if names := envs.SecretNames("test"); len(names) != 1 || names[0] != "token" {
		t.Fatalf("密钥名单不对：%v", names)
	}
}

func TestTheEnvironmentIsRenamedWithItsVariablesAndSecrets(t *testing.T) {
	a := newApp(t)
	envs := Environments{App: a}
	if err := envs.Save(model.Environment{Name: "old", Variables: map[string]string{"host": "example.com"}}); err != nil {
		t.Fatalf("保存环境失败：%v", err)
	}
	if err := envs.SetSecret("old", "token", "s3cr3t"); err != nil {
		t.Fatalf("保存密钥失败：%v", err)
	}
	if err := envs.Use("old"); err != nil {
		t.Fatalf("切换环境失败：%v", err)
	}

	if err := envs.Rename("old", "new"); err != nil {
		t.Fatalf("改不了名字：%v", err)
	}

	// The old file is gone, and the new one holds the variables.
	if _, err := os.Stat(filepath.Join(a.store.Root(), "environments", "old.json")); !os.IsNotExist(err) {
		t.Fatalf("旧的环境文件还在：%v", err)
	}
	env, err := envs.Load("new")
	if err != nil {
		t.Fatalf("读不了环境：%v", err)
	}
	if env.Variables["host"] != "example.com" {
		t.Fatalf("变量没跟着改名：%v", env.Variables)
	}
	// The secrets go with it too.
	if names := envs.SecretNames("new"); len(names) != 1 || names[0] != "token" {
		t.Fatalf("密钥没跟着改名：%v", names)
	}
	// The environment in use keeps being in use.
	if envs.Current() != "new" {
		t.Fatalf("用的还是旧环境：%q", envs.Current())
	}
}

func TestSendRunsTheRequestAndChecksItsAssertions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":7,"name":"莫问"}`))
	}))
	defer srv.Close()

	a := newApp(t)
	req := model.Request{
		Method: "POST",
		URL:    srv.URL + "/users",
		Body:   model.Body{Type: model.BodyJSON, Content: `{"name":"莫问"}`},
		Assertions: []model.Assertion{
			{Type: model.AssertStatus, Operator: "eq", Value: "201", Enabled: true},
			{Type: model.AssertJSONPath, Operator: "eq", Path: "$.id", Value: "7", Enabled: true},
		},
	}
	result, err := HTTP{App: a}.Send(context.Background(), req)
	if err != nil {
		t.Fatalf("发送失败：%v", err)
	}
	if result.Response.Status != 201 {
		t.Fatalf("状态码不对：%d", result.Response.Status)
	}
	if len(result.Assertions) != 2 {
		t.Fatalf("断言条数不对：%d", len(result.Assertions))
	}
	for _, r := range result.Assertions {
		if !r.Passed {
			t.Fatalf("断言没通过：%+v", r)
		}
	}
}

func TestSendReportsTheVariablesNothingDefines(t *testing.T) {
	a := newApp(t)
	req := model.Request{Method: "GET", URL: "https://api.example.com/{{host}}/users"}
	missing := (HTTP{App: a}).Missing(req)
	if len(missing) != 1 || missing[0] != "host" {
		t.Fatalf("缺失变量不对：%v", missing)
	}
}

func TestPreScriptSetsARuntimeVariable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("id"); got != "42" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	a := newApp(t)
	req := model.Request{
		Method:    "GET",
		URL:       srv.URL + "/users",
		Params:    []model.KeyValue{{Key: "id", Value: "{{id}}", Enabled: true}},
		PreScript: `setVar("id", "42")`,
	}
	result, err := (HTTP{App: a}).Send(context.Background(), req)
	if err != nil {
		t.Fatalf("发送失败：%v", err)
	}
	if result.Response.Status != 200 {
		t.Fatalf("前置脚本没起作用：%+v", result.Response)
	}
}

func TestRunCollectionReportsEveryRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	a := newApp(t)
	requests := Requests{App: a}
	if err := a.store.CreateCollection("跑"); err != nil {
		t.Fatalf("新建集合失败：%v", err)
	}
	if _, err := requests.New("跑", "", "好的"); err != nil {
		t.Fatalf("新建请求失败：%v", err)
	}
	if _, err := requests.New("跑", "", "坏的"); err != nil {
		t.Fatalf("新建请求失败：%v", err)
	}
	bad, _ := requests.Load("跑", "坏的.json")
	bad.URL = srv.URL + "/bad"
	bad.Assertions = []model.Assertion{{Type: model.AssertStatus, Operator: "eq", Value: "200", Enabled: true}}
	if err := requests.Save("跑", "坏的.json", bad); err != nil {
		t.Fatalf("保存请求失败：%v", err)
	}
	good, _ := requests.Load("跑", "好的.json")
	good.URL = srv.URL + "/ok"
	if err := requests.Save("跑", "好的.json", good); err != nil {
		t.Fatalf("保存请求失败：%v", err)
	}

	report, err := (RunnerService{App: a}).Run(context.Background(), "跑", "")
	if err != nil {
		t.Fatalf("跑集合失败：%v", err)
	}
	if report.Total != 2 || report.Passed != 1 || report.Failed != 1 {
		t.Fatalf("报告不对：%+v", report)
	}
	md := (RunnerService{App: a}).ReportMarkdown(report)
	if !strings.Contains(md, "运行报告") || !strings.Contains(md, "❌") {
		t.Fatalf("Markdown 报告不对：\n%s", md)
	}
}

func TestRunPassesTheRuntimeVariableToTheNextRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/first" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"42"}`))
			return
		}
		if r.URL.Query().Get("id") != "42" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	a := newApp(t)
	requests := Requests{App: a}
	if err := a.store.CreateCollection("串"); err != nil {
		t.Fatalf("新建集合失败：%v", err)
	}
	first, err := requests.New("串", "", "先")
	if err != nil {
		t.Fatalf("新建请求失败：%v", err)
	}
	first.URL = srv.URL + "/first"
	first.PostScript = `setVar("id", json.id)`
	if err := requests.Save("串", "先.json", first); err != nil {
		t.Fatalf("保存请求失败：%v", err)
	}
	second, err := requests.New("串", "", "后")
	if err != nil {
		t.Fatalf("新建请求失败：%v", err)
	}
	second.URL = srv.URL + "/second?id={{id}}"
	if err := requests.Save("串", "后.json", second); err != nil {
		t.Fatalf("保存请求失败：%v", err)
	}

	report, err := (RunnerService{App: a}).Run(context.Background(), "串", "")
	if err != nil {
		t.Fatalf("跑集合失败：%v", err)
	}
	if report.Failed != 0 {
		t.Fatalf("运行变量没有传给下一个请求：%+v", report.Results)
	}
}

func TestImportCurlAndExportCollection(t *testing.T) {
	a := newApp(t)
	if err := a.store.CreateCollection("导入"); err != nil {
		t.Fatalf("新建集合失败：%v", err)
	}
	curl := `curl 'https://api.example.com/users?page=1' -H 'Accept: application/json' --data-raw '{"name":"莫问"}'`
	req, err := (ImportExport{App: a}).ImportCurl(curl)
	if err != nil {
		t.Fatalf("导入 cURL 失败：%v", err)
	}
	if req.URL != "https://api.example.com/users?page=1" {
		t.Fatalf("URL 不对：%s", req.URL)
	}
	if err := a.store.SaveRequest("导入", "导入的.json", req); err != nil {
		t.Fatalf("保存失败：%v", err)
	}
}

func TestAIStreamRefusesWhenTheAIisOff(t *testing.T) {
	a := newApp(t)
	cfg := a.store.LoadConfig()
	cfg.AI.Enabled = false
	if err := a.store.SaveConfig(cfg); err != nil {
		t.Fatalf("保存配置失败：%v", err)
	}
	err := (AI{App: a}).Stream(context.Background(), "docs", model.Request{}, model.Response{}, "", nil)
	if err == nil {
		t.Fatal("AI 关着的时候不该成功")
	}
	if !strings.Contains(err.Error(), "关闭") {
		t.Fatalf("报错文案不对：%v", err)
	}
}
