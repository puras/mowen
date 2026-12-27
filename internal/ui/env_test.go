package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// addEnvVar writes a variable into the environment being edited, as the
// user does in the panel.
func addEnvVar(t *testing.T, st *State, key, value string) {
	t.Helper()
	st.AddEnvVar()
	rows := st.EnvRows.Peek()
	if len(rows) == 0 {
		t.Fatal("没有加上变量")
	}
	last := rows[len(rows)-1]
	st.EnvCellSignal(last.ID, "key").Set(key)
	st.EnvCellSignal(last.ID, "value").Set(value)
	st.SetEnvVars(changeEnvRow(rows, last.ID, func(x *envrow) {
		x.Key = key
		x.Value = value
	}))
}

// TestAVariableIsKeptInTheEnvironment checks that a variable written in
// the panel is kept on the disk, with its name and its value.
func TestAVariableIsKeptInTheEnvironment(t *testing.T) {
	st := newTestState(t)
	st.NewEnvironment()
	name := st.EnvEdit.Peek()
	if name == "" {
		t.Fatal("新环境没有被打开来编辑")
	}
	addEnvVar(t, st, "host", "example.com")

	_, _, envSvc, _, _, _, _, _, _ := st.Services()
	env, err := envSvc.Load(name)
	if err != nil {
		t.Fatalf("读不了环境：%v", err)
	}
	if env.Variables["host"] != "example.com" {
		t.Fatalf("环境里没有那个变量：%+v", env.Variables)
	}
}

// TestTheRequestUsesTheVariableOfTheEnvironmentInUse checks that the
// placeholders of a request are filled with the variables of the
// environment in use.
func TestTheRequestUsesTheVariableOfTheEnvironmentInUse(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query().Get("host")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	st := newTestState(t)
	st.NewEnvironment()
	name := st.EnvEdit.Peek()
	addEnvVar(t, st, "host", "example.com")
	st.UseEnv(name)

	_, _, _, httpSvc, _, _, _, _, _ := st.Services()
	res, err := httpSvc.Send(context.Background(), model.Request{
		Method: "GET",
		URL:    srv.URL + "/ping?host={{host}}",
	})
	if err != nil {
		t.Fatalf("请求发不出去：%v", err)
	}
	if res.Response.Error != "" {
		t.Fatalf("请求出了错：%s", res.Response.Error)
	}
	if got != "example.com" {
		t.Fatalf("服务器收到的是 %q，不是环境里的值", got)
	}
}

// TestAnotherEnvironmentIsUsedAfterItIsPicked checks that the
// environment in use is the one the user picked, and that the request
// takes its variables from it.
func TestAnotherEnvironmentIsUsedAfterItIsPicked(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query().Get("host")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	st := newTestState(t)
	// Two environments, with a value of their own.
	st.NewEnvironment()
	one := st.EnvEdit.Peek()
	addEnvVar(t, st, "host", "one.example.com")
	st.NewEnvironment()
	two := st.EnvEdit.Peek()
	addEnvVar(t, st, "host", "two.example.com")

	// The first one is in use.
	st.UseEnv(one)
	_, _, _, httpSvc, _, _, _, _, _ := st.Services()
	req := model.Request{Method: "GET", URL: srv.URL + "/ping?host={{host}}"}
	if _, err := httpSvc.Send(context.Background(), req); err != nil {
		t.Fatalf("请求发不出去：%v", err)
	}
	if got != "one.example.com" {
		t.Fatalf("用的是 %q，不是第一个环境的值", got)
	}

	// The other one is picked: the request takes its variables from it.
	st.UseEnv(two)
	if _, err := httpSvc.Send(context.Background(), req); err != nil {
		t.Fatalf("请求发不出去：%v", err)
	}
	if got != "two.example.com" {
		t.Fatalf("换了环境，用的还是 %q", got)
	}
}

// TestTheEnvironmentPanelShowsTheVariables checks that the panel shows
// the environments and the variables of the one being edited, and that
// the drop-down of the toolbar says which environment is in use.
func TestTheEnvironmentPanelShowsTheVariables(t *testing.T) {
	st := newTestState(t)
	st.NewEnvironment()
	name := st.EnvEdit.Peek()
	addEnvVar(t, st, "host", "example.com")
	st.UseEnv(name)

	st.Panel.Set("env")
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	if !tt.HasText("添加变量") {
		t.Fatalf("环境面板里没有添加变量的按钮：%q", tt.Texts())
	}
	if !tt.HasText(name) {
		t.Fatalf("环境面板里没有那个环境：%q", tt.Texts())
	}
	if !tt.HasText("host") {
		t.Fatalf("环境面板里没有那个变量：%q", tt.Texts())
	}
	// The drop-down of the toolbar says which environment is in use.
	if !tt.HasText("环境 · " + name) {
		t.Fatalf("工具栏没有说当前环境：%q", tt.Texts())
	}
}

// TestTheEnvironmentIsRenamed checks that the environment takes the new
// name the user gives it, with its variables, and that the panel shows
// the new name.
func TestTheEnvironmentIsRenamed(t *testing.T) {
	st := newTestState(t)
	st.NewEnvironment()
	old := st.EnvEdit.Peek()
	addEnvVar(t, st, "host", "example.com")

	st.AskRenameEnv(old)
	if !st.NameOpen.Peek() {
		t.Fatal("重命名的框没有打开")
	}
	st.NameText.Set("上线")
	st.MakeNew()
	st.Panel.Set("env")
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	if st.NameOpen.Peek() {
		t.Error("改完名字框没有关上")
	}
	if !tt.HasText("上线") {
		t.Fatalf("面板里没有新名字：%q", tt.Texts())
	}
	if tt.HasText(old) {
		t.Fatalf("面板里还有旧名字：%q", tt.Texts())
	}
	// The variables went with it.
	_, _, envSvc, _, _, _, _, _, _ := st.Services()
	env, err := envSvc.Load("上线")
	if err != nil {
		t.Fatalf("读不了环境：%v", err)
	}
	if env.Variables["host"] != "example.com" {
		t.Fatalf("变量没跟着改名：%v", env.Variables)
	}
	if _, err := envSvc.Load(old); err == nil {
		t.Fatalf("旧的环境还在：%v", old)
	}
}

// TestTheEnvironmentIsDeleted checks that deleting an environment takes
// it and its variables away.
func TestTheEnvironmentIsDeleted(t *testing.T) {
	st := newTestState(t)
	st.NewEnvironment()
	name := st.EnvEdit.Peek()
	addEnvVar(t, st, "host", "example.com")
	st.UseEnv(name)

	st.AskConfirm("删掉环境？", func() { st.DeleteEnv(name) })
	st.Confirm()
	st.Toast.Set("")
	st.Panel.Set("env")
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	if tt.HasText(name) {
		t.Fatalf("环境还在面板里：%q", tt.Texts())
	}
	_, _, envSvc, _, _, _, _, _, _ := st.Services()
	if _, err := envSvc.Load(name); err == nil {
		t.Fatalf("环境还在磁盘上：%v", name)
	}
	// Nothing is in use any more.
	if st.Env.Peek() != "" {
		t.Fatalf("还在用那个环境：%q", st.Env.Peek())
	}
}

// TestAVariableIsDeleted checks that deleting a variable takes it away
// from the environment.
func TestAVariableIsDeleted(t *testing.T) {
	st := newTestState(t)
	st.NewEnvironment()
	name := st.EnvEdit.Peek()
	addEnvVar(t, st, "host", "example.com")
	addEnvVar(t, st, "port", "8080")

	// The first variable goes away.
	rows := st.EnvRows.Peek()
	st.SetEnvVars(dropEnvRow(rows, rows[0].ID))

	_, _, envSvc, _, _, _, _, _, _ := st.Services()
	env, err := envSvc.Load(name)
	if err != nil {
		t.Fatalf("读不了环境：%v", err)
	}
	if _, ok := env.Variables["host"]; ok {
		t.Fatalf("删掉的变量还在：%v", env.Variables)
	}
	if env.Variables["port"] != "8080" {
		t.Fatalf("留下的变量没了：%v", env.Variables)
	}
}

// TestTypingInAVariableKeepsTheFocus checks that the box being typed
// in keeps the focus while the user types: the line is not rebuilt
// under the user's hands.
func TestTypingInAVariableKeepsTheFocus(t *testing.T) {
	st := newTestState(t)
	st.NewEnvironment()
	name := st.EnvEdit.Peek()
	addEnvVar(t, st, "host", "example.com")
	st.Panel.Set("env")
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	if err := tt.Focus("值"); err != nil {
		t.Fatalf("找不到值的输入框：%v", err)
	}
	tt.Type("x")
	tt.Frame()
	if !tt.Focused("值") {
		t.Fatalf("输入的时候输入框丢了焦点：%q", tt.Texts())
	}
	// And what was typed is written down.
	_, _, envSvc, _, _, _, _, _, _ := st.Services()
	env, err := envSvc.Load(name)
	if err != nil {
		t.Fatalf("读不了环境：%v", err)
	}
	if env.Variables["host"] != "example.comx" {
		t.Fatalf("打的字没有存下来：%+v", env.Variables)
	}

	// The name of the variable is written in another box, and the list
	// of the environments is read again: the box keeps the focus all
	// the same.
	if err := tt.Focus("变量名"); err != nil {
		t.Fatalf("找不到变量名的输入框：%v", err)
	}
	tt.Type("h")
	tt.Frame()
	if !tt.Focused("变量名") {
		t.Fatalf("输入的时候输入框丢了焦点：%q", tt.Texts())
	}
}

// TestTheVariablesOfTheEnvironmentAreWritten checks that changing the
// value of a variable keeps the change, and that a variable whose name
// is empty is not kept.
func TestTheVariablesOfTheEnvironmentAreWritten(t *testing.T) {
	st := newTestState(t)
	st.NewEnvironment()
	name := st.EnvEdit.Peek()
	addEnvVar(t, st, "host", "example.com")

	rows := st.EnvRows.Peek()
	st.EnvCellSignal(rows[0].ID, "value").Set("other.example.com")
	st.SetEnvVars(changeEnvRow(rows, rows[0].ID, func(x *envrow) {
		x.Value = "other.example.com"
	}))

	_, _, envSvc, _, _, _, _, _, _ := st.Services()
	env, err := envSvc.Load(name)
	if err != nil {
		t.Fatalf("读不了环境：%v", err)
	}
	if env.Variables["host"] != "other.example.com" {
		t.Fatalf("改的值没有存下来：%+v", env.Variables)
	}

	// A line without a name is nothing: it is not kept.
	st.AddEnvVar()
	empty := st.EnvRows.Peek()
	st.SetEnvVars(empty)
	env, err = envSvc.Load(name)
	if err != nil {
		t.Fatalf("读不了环境：%v", err)
	}
	if len(env.Variables) != 1 {
		t.Fatalf("环境里有了不该有的变量：%+v", env.Variables)
	}
}
