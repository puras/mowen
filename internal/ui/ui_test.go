package ui

import (
	"context"
	"image"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"mowen/internal/app"
	"mowen/internal/model"
)

// newTestState returns a state with a workspace in a temporary directory,
// so a test never touches the workspace of the user.
func newTestState(t *testing.T) *State {
	t.Helper()
	dir := t.TempDir()
	// The home of the test is a temporary directory, so the tests never
	// touch what the app keeps between the sessions of the user.
	t.Setenv("HOME", t.TempDir())
	a := app.New()
	w := app.Workspace{App: a}
	if err := w.Open(dir); err != nil {
		t.Fatalf("打不开工作区：%v", err)
	}
	st := NewState(a)
	st.Workspace.Set(w.Root())
	st.Refresh()
	return st
}

// TestViewShowsTheWindow checks that the window opens with its parts in
// place: the toolbar, the sidebar and the builder.
func TestViewShowsTheWindow(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	if !tt.HasText("MoWen 莫问") {
		t.Errorf("窗口没有标题：%q", tt.Texts())
	}
	if !tt.HasText("调得通，才算写完。") {
		t.Errorf("窗口没有口号：%q", tt.Texts())
	}
	if !tt.HasText("集合") {
		t.Errorf("窗口没有侧栏：%q", tt.Texts())
	}
	if !tt.HasText("发送") {
		t.Errorf("窗口没有发送按钮：%q", tt.Texts())
	}
}

// TestSendShowsTheResponse sends a request to a server of the test and
// checks that the answer reaches the window.
func TestSendShowsTheResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.DraftURL.Set(srv.URL + "/ping")
	st.Send(context.Background())

	// The answer comes back in a goroutine, so the window is given the
	// frames it needs to show it.
	for i := 0; i < 200; i++ {
		tt.Frame()
		if st.Response.Peek().Status != 0 {
			break
		}
	}
	res := st.Response.Peek()
	if res.Status != http.StatusOK {
		t.Fatalf("状态码是 %d，错误 %q", res.Status, res.Error)
	}
	if res.Body != `{"ok":true}` {
		t.Errorf("响应体是 %q", res.Body)
	}
	if !tt.HasText("200") {
		t.Errorf("窗口没有状态码：%q", tt.Texts())
	}
}

// TestSaveAndReload saves a request and opens it again, to check that the
// builder and the workspace agree.
func TestSaveAndReload(t *testing.T) {

	st := newTestState(t)

	col := "测试集合"
	st.NewCollection(col)
	st.Collection.Set(col)
	st.NewRequest("问候", "")
	st.DraftURL.Set("https://example.invalid/greet")
	st.DraftMethod.Set("POST")
	st.Save()

	path := filepath.Join(st.Workspace.Peek(), "collections", col, "问候.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("请求没有存下：%v", err)
	}

	st.LoadRequest(col, "问候.json")
	if st.DraftURL.Peek() != "https://example.invalid/greet" {
		t.Errorf("读回来的地址是 %q", st.DraftURL.Peek())
	}
	if st.DraftMethod.Peek() != "POST" {
		t.Errorf("读回来的方法是 %q", st.DraftMethod.Peek())
	}
}

// TestTypingKeepsTheFocusOfTheBox checks that the box being typed in
// keeps the focus while the user types: the line is not rebuilt under
// the user's hands.
func TestTypingKeepsTheFocusOfTheBox(t *testing.T) {
	st := newTestState(t)
	st.SetParams([]row{{ID: 1, Key: "a", Value: "1", Enabled: true}})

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
	// And what was typed is what the request holds.
	if got := st.Request.Peek().Params[0].Value; got != "1x" {
		t.Fatalf("打的字没有存下来：%q", got)
	}
}

// TestTheTablesKeepTheirLines checks that a line of the parameters keeps
// its text when another line is added.
func TestTheTablesKeepTheirLines(t *testing.T) {
	st := newTestState(t)

	st.SetParams([]row{{ID: 1, Key: "a", Value: "1", Enabled: true}})
	first := st.CellSignal(1, "key")
	first.Set("a")

	st.SetParams(append(st.Params.Peek(), row{ID: 2, Key: "b", Value: "2", Enabled: true}))

	if first.Peek() != "a" {
		t.Errorf("加了行之后，原来的行成了 %q", first.Peek())
	}
	if len(st.Params.Peek()) != 2 {
		t.Errorf("表里有 %d 行", len(st.Params.Peek()))
	}
}

// TestTheAssertionsComeBack checks that the assertions of a request reach
// the builder and the request again.
func TestTheAssertionsComeBack(t *testing.T) {
	st := newTestState(t)

	st.Assertions.Set([]arow{{
		ID: 1, Type: model.AssertStatus, Operator: "equals", Path: "", Value: "200", Enabled: true,
	}})
	st.syncRequest()

	req := st.Collect()
	if len(req.Assertions) != 1 {
		t.Fatalf("请求里有 %d 条断言", len(req.Assertions))
	}
	if req.Assertions[0].Value != "200" {
		t.Errorf("断言的值是 %q", req.Assertions[0].Value)
	}
}

// TestThePanelsOpen checks that the panes of the window open and close.
func TestThePanelsOpen(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	for _, panel := range []string{"settings", "runner", "ai", "import", "env", "new"} {
		st.Panel.Set(panel)
		tt.Frame()
		if st.Panel.Peek() != panel {
			t.Errorf("面板 %q 没打开", panel)
		}
	}
	st.Panel.Set("")
	tt.Frame()
}

// TestTheNewPanelMakesARequest checks that the box of new makes a request
// in the collection in use.
func TestTheNewPanelMakesARequest(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("测试")
	st.Collection.Set("测试")
	st.AskNew("测试", "", "request")
	tt.Frame()

	if !st.NameOpen.Peek() {
		t.Error("新建的框没有打开")
	}
	if !tt.HasText("新建请求") {
		t.Errorf("新建的框没有打开：%q", tt.Texts())
	}

	st.NameText.Set("问候")
	st.MakeNew()
	tt.Frame()

	path := filepath.Join(st.Workspace.Peek(), "collections", "测试", "问候.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("请求没有建出来：%v", err)
	}
	if st.Panel.Peek() != "" {
		t.Errorf("建完之后面板没有回到主界面：%q", st.Panel.Peek())
	}
	if st.NameOpen.Peek() {
		t.Error("建完之后框没有关上")
	}
}

// TestTheRightClickMakesAThing checks the menu of the right button on a
// collection: it makes a request or a folder right there.
func TestTheRightClickMakesAThing(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("测试")
	st.Collection.Set("测试")
	tt.Frame()

	// The right button on the collection opens its menu.
	if err := tt.RightClick("集合 测试"); err != nil {
		t.Fatalf("右键点不到集合：%v", err)
	}
	tt.Frame()
	if !tt.HasText("新建文件夹") {
		t.Fatalf("右键菜单没有打开：%q", tt.Texts())
	}

	// Choosing a folder in the menu opens the box that asks its name.
	if err := tt.Click("新建文件夹"); err != nil {
		t.Fatalf("点不到新建文件夹：%v", err)
	}
	tt.Frame()
	if !st.NameOpen.Peek() {
		t.Fatal("新建文件夹的框没有打开")
	}
	if st.NewIn.Peek().Kind != "folder" {
		t.Errorf("要新建的不是文件夹：%q", st.NewIn.Peek().Kind)
	}
	if st.NewIn.Peek().Collection != "测试" {
		t.Errorf("建错了集合：%q", st.NewIn.Peek().Collection)
	}

	st.NameText.Set("示例")
	st.MakeNew()
	tt.Frame()

	dir := filepath.Join(st.Workspace.Peek(), "collections", "测试", "示例")
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("文件夹没有建出来：%v", err)
	}
}

// TestTheSidebarShowsOnlyTheNameOfTheWorkspace checks that the sidebar
// says where the workspace is by its name, not by its whole path.
func TestTheSidebarShowsOnlyTheNameOfTheWorkspace(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.Workspace.Set("/Users/某人/工作区/我的工程")
	tt.Frame()

	if !tt.HasText("我的工程") {
		t.Errorf("侧栏没有说工作区的名字：%q", tt.Texts())
	}
	if tt.HasText("/Users/某人/工作区") {
		t.Errorf("侧栏把整条路径都摊开了：%q", tt.Texts())
	}
	// The label and the name are on one line, side by side, not one
	// under the other.
	label, ok := tt.Find("工作区")
	if !ok {
		t.Fatalf("找不到「工作区」这几个字")
	}
	name, ok := tt.Find("我的工程")
	if !ok {
		t.Fatalf("找不到工作区的名字")
	}
	if label.Y != name.Y {
		t.Errorf("「工作区」和名字串行了：%v 和 %v", label, name)
	}
	if label.X+label.W > name.X {
		t.Errorf("「工作区」和名字叠在一起了：%v 和 %v", label, name)
	}
}

// TestTheSidebarCanBeResized checks that the sidebar has a width of its
// own, so the user can drag the divider between it and the panels.
func TestTheSidebarCanBeResized(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	st.SidebarWidth.Set(240)
	tt.Frame()
	before, ok := tt.Find("请求地址")
	if !ok {
		t.Fatalf("窗口里没有请求地址框")
	}
	st.SidebarWidth.Set(400)
	tt.Frame()
	after, ok := tt.Find("请求地址")
	if !ok {
		t.Fatalf("窗口里没有请求地址框")
	}
	if after.X <= before.X {
		t.Fatalf("侧栏变宽了，面板没有跟着让开：%v -> %v", before.X, after.X)
	}
}

// TestTheRequestsShowTheOrderTheUserGaveThem checks the order the tree
// keeps after a request was dragged to another place.
func TestTheRequestsShowTheOrderTheUserGaveThem(t *testing.T) {
	names := []string{"a.json", "b.json", "c.json"}
	got := reorderNames(names, "c.json", "a.json", false)
	want := []string{"a.json", "c.json", "b.json"}
	if len(got) != len(want) {
		t.Fatalf("the order is %v, not %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("the order is %v, not %v", got, want)
		}
	}
	// Dropped above the row it was let go over, it goes before it.
	got = reorderNames(names, "c.json", "b.json", true)
	want = []string{"a.json", "c.json", "b.json"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("the order is %v, not %v", got, want)
		}
	}
	// A request that is not in the folder is not moved.
	if reorderNames(names, "z.json", "a.json", true) != nil {
		t.Fatalf("a request that is not there was moved: %v", reorderNames(names, "z.json", "a.json", true))
	}
}

// TestDraggingARequestChangesItsPlace checks that a request that was
// dragged to another place keeps that place in the tree and on disk.
func TestDraggingARequestChangesItsPlace(t *testing.T) {
	st := newTestState(t)
	w, reqs, _, _, _, _, _, _ := st.Services()
	if err := w.CreateCollection("c"); err != nil {
		t.Fatalf("建不了集合：%v", err)
	}
	if _, err := reqs.New("c", "", "一"); err != nil {
		t.Fatalf("建不了请求：%v", err)
	}
	if _, err := reqs.New("c", "", "二"); err != nil {
		t.Fatalf("建不了请求：%v", err)
	}
	st.Refresh()
	children := st.Tree.Peek()[0].Children
	if len(children) != 2 || children[0].Name != "一" {
		t.Fatalf("the requests are not in the order they were added: %v", children)
	}
	var one, two model.TreeNode
	for _, c := range children {
		if c.Name == "一" {
			one = c
		} else {
			two = c
		}
	}
	// The request is dragged onto the other one: it goes before it.
	st.ReorderRequest(dragReq{Collection: "c", Path: two.Path}, one, ui.Point{}, ui.Element{})
	children = st.Tree.Peek()[0].Children
	if len(children) != 2 || children[0].Name != "二" {
		t.Fatalf("the request did not move: %v", children)
	}
	// The order is on disk, not only in the window.
	tree, err := w.Tree("c")
	if err != nil {
		t.Fatalf("读不了集合：%v", err)
	}
	if len(tree) != 2 || tree[0].Name != "二" {
		t.Fatalf("the order is not on disk: %v", tree)
	}
}

// TestDraggingARequestInTheTreeMovesIt checks that a request can be
// dragged to another place in the tree, and stays there.
func TestDraggingARequestInTheTreeMovesIt(t *testing.T) {
	st := newTestState(t)
	w, reqs, _, _, _, _, _, _ := st.Services()
	if err := w.CreateCollection("c"); err != nil {
		t.Fatalf("建不了集合：%v", err)
	}
	if _, err := reqs.New("c", "", "一"); err != nil {
		t.Fatalf("建不了请求：%v", err)
	}
	if _, err := reqs.New("c", "", "二"); err != nil {
		t.Fatalf("建不了请求：%v", err)
	}
	st.Refresh()
	st.Expanded.Add("c")
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()
	handle, ok := tt.Find("⋮⋮")
	if !ok {
		t.Fatalf("树里没有拖动的手柄：%q", tt.Texts())
	}
	target, ok := tt.Find("请求 二")
	if !ok {
		t.Fatalf("树里没有第二个请求：%q", tt.Texts())
	}
	// The handle is let go over the lower half of the other request, so
	// it goes after it.
	tt.Drag(
		ui.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2},
		ui.Point{X: target.X + target.W/2, Y: target.Y + target.H - 1},
	)
	tt.Frame()
	children := st.Tree.Peek()[0].Children
	if len(children) != 2 || children[0].Name != "二" {
		t.Fatalf("the request was not moved: %v", children)
	}
}

// TestTheEnvironmentIsNotInTheSidebar checks that the environment, which
// belongs to the whole workspace and not to a collection, is entered from
// the toolbar on the right and not from the sidebar.
func TestTheEnvironmentIsNotInTheSidebar(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.Env.Set("开发")
	tt.Frame()

	env, ok := tt.Find("环境 · 开发")
	if !ok {
		t.Fatalf("找不到环境按钮：%q", tt.Texts())
	}
	// The sidebar is 268 wide: the environment is to the right of it.
	if env.X < 268 {
		t.Errorf("「环境」还在侧栏里：%v", env)
	}
	// The button says which environment is in use.
	if !tt.HasText("环境 · 开发") {
		t.Errorf("按钮没有说当前环境：%q", tt.Texts())
	}
}

// TestTheWelcomePanelTakesAPathOrAFolder checks that the workspace can
// be named by hand or picked with the folder chooser.
func TestTheWelcomePanelTakesAPathOrAFolder(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.Panel.Set("welcome")
	tt.Frame()
	if !tt.HasText("浏览…") {
		t.Errorf("没有选文件夹的入口：%q", tt.Texts())
	}

	// A name on its own goes into the home directory of the user, and
	// the app says where that is.
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("没有主目录：%v", err)
	}
	st.WelcomeName.Set("我的工作区")
	tt.Frame()
	if !tt.HasText(filepath.Join(home, "我的工作区")) {
		t.Errorf("没有告诉用户工作区会在哪：%q", tt.Texts())
	}

	// A full path is taken as it is.
	st.WelcomeName.Set("/tmp/我的工作区")
	tt.Frame()
	if !tt.HasText("/tmp/我的工作区") {
		t.Errorf("全路径没有被用上：%q", tt.Texts())
	}
}

// TestTheFirstRunAsksForAWorkspace checks that the app asks for a
// workspace instead of making a default one behind the back of the user.
func TestTheFirstRunAsksForAWorkspace(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	// The welcome panel says what a workspace is and offers to make one.
	st.Panel.Set("welcome")
	tt.Frame()
	if !tt.HasText("还没有工作区") {
		t.Errorf("没有问要不要建工作区：%q", tt.Texts())
	}
	if !tt.HasText("创建工作区") {
		t.Errorf("没有建工作区的入口：%q", tt.Texts())
	}

	// The workspace of the user is not touched by the test.
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("没有主目录：%v", err)
	}
	marker := filepath.Join(home, ".mowen", "workspace")
	old, _ := os.ReadFile(marker)
	defer func() { _ = os.WriteFile(marker, old, 0o644) }()

	// Making a workspace puts it where the user said, and leaves it empty.
	dir := filepath.Join(t.TempDir(), "我的工作区")
	st.WelcomeName.Set(dir)
	st.CreateWorkspace(false)
	tt.Frame()

	if st.Panel.Peek() != "" {
		t.Errorf("建好工作区后没有回到主界面：%q", st.Panel.Peek())
	}
	if st.Workspace.Peek() != dir {
		t.Errorf("打开的不是新建的工作区：%q", st.Workspace.Peek())
	}
	collections := filepath.Join(dir, "collections")
	entries, err := os.ReadDir(collections)
	if err != nil {
		t.Fatalf("工作区没有建好：%v", err)
	}
	if len(entries) != 0 {
		t.Errorf("新工作区里不该有东西：%v", entries)
	}
}

// TestTheFolderMenuMakesItInside checks that the menu of a folder makes
// the new thing inside that folder.
func TestTheFolderMenuMakesItInside(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("测试")
	st.Collection.Set("测试")
	st.NewFolderIn("测试", "", "示例")
	tt.Frame()

	// The right button on the folder opens its menu.
	if err := tt.RightClick("文件夹 示例"); err != nil {
		t.Fatalf("右键点不到文件夹：%v", err)
	}
	tt.Frame()

	if err := tt.Click("新建文件夹"); err != nil {
		t.Fatalf("点不到新建文件夹：%v", err)
	}
	tt.Frame()
	if st.NewIn.Peek().Folder != "示例" {
		t.Errorf("建的不是示例的子文件夹：%q", st.NewIn.Peek().Folder)
	}

	st.NameText.Set("子")
	st.MakeNew()
	tt.Frame()

	dir := filepath.Join(st.Workspace.Peek(), "collections", "测试", "示例", "子")
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("子文件夹没有建在示例里面：%v", err)
	}
}

// TestTheDoubleClickOpensAndClosesAFolder checks that a double click on a
// folder opens it and closes it again.
func TestTheDoubleClickOpensAndClosesAFolder(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("测试")
	st.Collection.Set("测试")
	st.NewFolderIn("测试", "", "示例")
	st.NewRequestIn("测试", "示例", "问候")
	// Making a request opens the folder it went into; close it again,
	// so the double click is what opens it here.
	st.Expanded.Delete(nodeKey("测试", "示例"))
	tt.Frame()

	// The folder is closed at first: the request inside it is not shown.
	if st.Expanded.Has(nodeKey("测试", "示例")) {
		t.Fatal("文件夹一开始就是开着的")
	}

	// A double click on it opens it.
	box, ok := tt.Find("文件夹 示例")
	if !ok {
		t.Fatalf("树里没有示例这个文件夹：%q", tt.Texts())
	}
	point := box.Center()
	tt.PressButton(point, 0, 2)
	tt.ReleaseButton(point, 0)
	tt.Frame()

	if !st.Expanded.Has(nodeKey("测试", "示例")) {
		t.Fatal("双击没有打开文件夹")
	}
	if !tt.HasText("问候") {
		t.Errorf("打开后看不见里面的请求：%q", tt.Texts())
	}

	// And again, to close it.
	tt.PressButton(point, 0, 2)
	tt.ReleaseButton(point, 0)
	tt.Frame()

	if st.Expanded.Has(nodeKey("测试", "示例")) {
		t.Fatal("双击没有关上文件夹")
	}
}

// TestTheRightClickRenamesAndDeletes checks the menu of the right button
// on a request: it renames it, copies it and deletes it.
func TestTheRightClickRenamesAndDeletes(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("测试")
	st.Collection.Set("测试")
	st.NewRequest("问候", "")
	tt.Frame()

	// The right button on the request opens its menu.
	if err := tt.RightClick("请求 问候"); err != nil {
		t.Fatalf("右键点不到请求：%v", err)
	}
	tt.Frame()
	if !tt.HasText("重命名") {
		t.Fatalf("右键菜单没有打开：%q", tt.Texts())
	}

	// Renaming asks for the new name.
	if err := tt.Click("重命名"); err != nil {
		t.Fatalf("点不到重命名：%v", err)
	}
	tt.Frame()
	if !st.NameOpen.Peek() {
		t.Fatal("重命名的框没有打开")
	}
	st.NameText.Set("你好")
	st.MakeNew()
	tt.Frame()

	renamed := filepath.Join(st.Workspace.Peek(), "collections", "测试", "你好.json")
	if _, err := os.Stat(renamed); err != nil {
		t.Fatalf("没有改名：%v", err)
	}

	// The right button on it again, to delete it.
	if err := tt.RightClick("请求 你好"); err != nil {
		t.Fatalf("右键点不到请求：%v", err)
	}
	tt.Frame()
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("点不到删除：%v", err)
	}
	tt.Frame()
	if !st.ConfirmOpen.Peek() {
		t.Fatal("删除前没有问一声")
	}
	st.Confirm()
	tt.Frame()

	if _, err := os.Stat(renamed); err == nil {
		t.Fatal("请求还在")
	}
}

// TestANewWorkspaceIsEmptyAndSaysSo checks that a workspace that is
// new has nothing in it, and that the window says so.
func TestANewWorkspaceIsEmptyAndSaysSo(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	if !tt.HasText("还没有集合") {
		t.Errorf("空工作区该说一声它还什么都没有：%q", tt.Texts())
	}
	if tt.HasText("示例") {
		t.Errorf("空工作区里不该有示例：%q", tt.Texts())
	}

	// The user makes a collection: the word about nothing goes, and
	// the collection shows up as the root of the tree.
	st.NewCollection("我的")
	tt.Frame()
	if tt.HasText("还没有集合") {
		t.Errorf("已经有集合了，还说没有：%q", tt.Texts())
	}
	if _, ok := tt.Find("集合 我的"); !ok {
		t.Errorf("集合没有在树里：%q", tt.Texts())
	}
}

// TestTheCollectionRootMakesAThing checks the menu of the right button
// on a collection at the root of the tree: it makes a request or a
// folder right there.
func TestTheCollectionRootMakesAThing(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("测试")
	st.Collection.Set("测试")
	tt.Frame()

	// The right button on the collection opens its menu.
	if err := tt.RightClick("集合 测试"); err != nil {
		t.Fatalf("右键点不到集合：%v", err)
	}
	tt.Frame()
	if !tt.HasText("新建文件夹") {
		t.Errorf("菜单没有打开：%q", tt.Texts())
	}

	// Choosing a folder in the menu opens the box that asks its name.
	if err := tt.Click("新建文件夹"); err != nil {
		t.Fatalf("点不到新建文件夹：%v", err)
	}
	tt.Frame()
	if !st.NameOpen.Peek() {
		t.Fatal("新建文件夹的框没有打开")
	}
	if st.NewIn.Peek().Kind != "folder" {
		t.Errorf("要新建的不是文件夹：%q", st.NewIn.Peek().Kind)
	}
	if st.NewIn.Peek().Collection != "测试" {
		t.Errorf("建错了集合：%q", st.NewIn.Peek().Collection)
	}

	st.NameText.Set("示例")
	st.MakeNew()
	tt.Frame()

	dir := filepath.Join(st.Workspace.Peek(), "collections", "测试", "示例")
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("文件夹没有建出来：%v", err)
	}
}

// TestTheCollectionsAreOneTree checks that every collection is a root of
// the same tree, and that what is in them hangs under it.
func TestTheCollectionsAreOneTree(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("甲")
	st.NewCollection("乙")
	st.NewRequestIn("甲", "", "问候")
	st.NewRequestIn("乙", "", "问好")
	tt.Frame()

	for _, label := range []string{"集合 甲", "集合 乙", "请求 问候", "请求 问好"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("树里没有 %q：%q", label, tt.Texts())
		}
	}
}

// TestTheSameNameInTwoCollections checks that the same name in two
// collections stays two things, and that the one that is opened is the
// one of its own collection.
func TestTheSameNameInTwoCollections(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("甲")
	st.NewCollection("乙")
	st.NewRequestIn("甲", "", "问候")
	st.NewRequestIn("乙", "", "问候")
	tt.Frame()

	// The two requests have the same name, but they are two nodes.
	if nodeKey("甲", "问候.json") == nodeKey("乙", "问候.json") {
		t.Fatal("两个集合里的同名请求撞了")
	}
	if node := findNode(st.Tree.Peek(), nodeKey("乙", "问候.json")); node == nil || node.Collection != "乙" {
		t.Fatalf("树里没有乙里的那个问候：%v", node)
	}

	// Opening the one of 乙 opens the one of 乙.
	st.LoadRequest("乙", "问候.json")
	if st.RequestCollection.Peek() != "乙" {
		t.Errorf("打开的是别的集合里的请求：%q", st.RequestCollection.Peek())
	}

	// And saving it goes back to where it came from.
	st.DraftURL.Set("https://example.invalid/greet")
	st.Save()
	tt.Frame()
	if st.RequestCollection.Peek() != "乙" {
		t.Errorf("保存到了别的集合：%q", st.RequestCollection.Peek())
	}
	saved, err := os.ReadFile(filepath.Join(st.Workspace.Peek(), "collections", "乙", "问候.json"))
	if err != nil {
		t.Fatalf("请求没有写下来：%v", err)
	}
	if !strings.Contains(string(saved), "example.invalid/greet") {
		t.Errorf("写下来的不是刚改的那个请求：%s", saved)
	}
}

// TestTheStatusBarStaysPut checks that the line at the bottom of the
// window is always there, and that a message in it does not shift it.
func TestTheStatusBarStaysPut(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	before, ok := tt.Find("状态栏位置")
	if !ok {
		t.Fatalf("窗口底部没有状态栏：%q", tt.Texts())
	}
	y := before.Center().Y

	// Something happens: the message shows in the bar that is already
	// there, and the bar does not move.
	st.Toast.Set("已保存")
	tt.Frame()
	if !tt.HasText("已保存") {
		t.Fatalf("消息没有显示出来：%q", tt.Texts())
	}
	after, ok := tt.Find("状态栏位置")
	if !ok {
		t.Fatalf("消息一来状态栏就没了：%q", tt.Texts())
	}
	if after.Center().Y != y {
		t.Errorf("消息把状态栏挤动了：%v → %v", y, after.Center().Y)
	}
}

// TestTheStatusBarSaysWhereTheRequestIs checks that the left of the
// status bar follows the request that is open: it says the collection
// and the path of it, not the collection alone.
func TestTheStatusBarSaysWhereTheRequestIs(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("甲")
	st.NewRequestIn("甲", "", "问候")
	tt.Frame()

	// Open the request: the bar says where it lives.
	st.LoadRequest("甲", "问候.json")
	tt.Frame()
	if !tt.HasText("甲/问候.json") {
		t.Fatalf("状态栏没有说请求在哪里：%q", tt.Texts())
	}

	// Open another one, and the bar follows.
	st.NewCollection("乙")
	st.NewRequestIn("乙", "", "再见")
	tt.Frame()
	st.LoadRequest("乙", "再见.json")
	tt.Frame()
	if !tt.HasText("乙/再见.json") {
		t.Fatalf("状态栏没有跟着换：%q", tt.Texts())
	}
	if tt.HasText("甲/问候.json") {
		t.Errorf("状态栏还在说上一个请求：%q", tt.Texts())
	}
}

// TestTheSendAndSaveAreByTheAddress checks that the send and the save
// buttons sit by the address of the request, where the request is
// written, and not up in the corner of the window.
func TestTheSendAndSaveAreByTheAddress(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	addr, ok := tt.Find("请求地址")
	if !ok {
		t.Fatalf("窗口里没有地址框：%q", tt.Texts())
	}
	send, ok := tt.Find("发送")
	if !ok {
		t.Fatalf("窗口里没有发送按钮：%q", tt.Texts())
	}
	save, ok := tt.Find("保存")
	if !ok {
		t.Fatalf("窗口里没有保存按钮：%q", tt.Texts())
	}

	// Both are to the right of the address, on its line.
	if send.Center().X < addr.Center().X {
		t.Errorf("发送按钮不在地址右边：地址 %v，发送 %v", addr.Center(), send.Center())
	}
	if save.Center().X < addr.Center().X {
		t.Errorf("保存按钮不在地址右边：地址 %v，保存 %v", addr.Center(), save.Center())
	}
	if save.Center().X > send.Center().X {
		t.Errorf("保存按钮跑到了发送按钮后面：保存 %v，发送 %v", save.Center(), send.Center())
	}
	// The same line: the corner of the window is above the builder.
	corner, ok := tt.Find("跑集合")
	if !ok {
		t.Fatalf("窗口里没有跑集合按钮：%q", tt.Texts())
	}
	if send.Center().Y <= corner.Center().Y {
		t.Errorf("发送按钮还在右上角，没有挪到地址旁边：发送 %v，右上角 %v", send.Center(), corner.Center())
	}
}

// TestTheCommandsAreThere checks that the palette of the window has the
// commands of the app.
func TestTheCommandsAreThere(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	commands := st.Commands()
	if len(commands) == 0 {
		t.Fatal("命令面板里没有命令")
	}
	seen := map[string]bool{}
	for _, c := range commands {
		if c.ID == "" {
			t.Error("有命令没有编号")
		}
		if seen[c.ID] {
			t.Errorf("命令 %q 有了两个", c.ID)
		}
		seen[c.ID] = true
	}

	st.RunCommand("settings")
	tt.Frame()
	if st.Panel.Peek() != "settings" {
		t.Errorf("命令没有打开设置面板：%q", st.Panel.Peek())
	}
	st.RunCommand("new")
	tt.Frame()
	if !st.NameOpen.Peek() {
		t.Errorf("命令没有打开新建的框：%q", tt.Texts())
	}
}

// TestTheToastShows checks that what happened is said in the window.
func TestTheToastShows(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.Toast.Set("已保存")
	tt.Frame()
	if !tt.HasText("已保存") {
		t.Errorf("窗口没有那句话：%q", tt.Texts())
	}
}

// TestTheLoadedRequestShowsItsRows checks that a request that was loaded
// shows the rows it holds.
func TestTheLoadedRequestShowsItsRows(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("测试")
	st.Collection.Set("测试")
	st.NewRequest("问候", "")
	st.DraftURL.Set("https://example.invalid/greet")
	st.DraftMethod.Set("POST")
	st.Save()

	st.LoadRequest("测试", "问候.json")
	tt.Frame()

	rows := st.Params.Peek()
	if len(rows) != blankRows {
		t.Errorf("表里有 %d 行，应该是 %d 行", len(rows), blankRows)
	}
	if got := st.Collect().Params; len(got) != 0 {
		t.Errorf("请求里有 %d 行参数", len(got))
	}
	if st.Dirty.Peek() {
		t.Error("刚读进来的请求不该是改过的")
	}

	// A row that is added gets an ID of its own, so the table keeps its
	// lines apart.
	st.SetParams([]row{{ID: st.nextID(), Key: "a", Value: "1", Enabled: true}})
	st.SetParams(append(st.Params.Peek(), row{ID: st.nextID(), Key: "b", Value: "2", Enabled: true}))
	if len(st.Params.Peek()) != 2 {
		t.Fatalf("表里有 %d 行", len(st.Params.Peek()))
	}
	if st.Params.Peek()[0].ID == st.Params.Peek()[1].ID {
		t.Error("两行的编号一样")
	}
}

// TestTheResponseSitsUnderTheRequest checks the layout: the request is
// written above and the response comes back below it, with a divider the
// user can drag.
func TestTheResponseSitsUnderTheRequest(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	// The tab of the request builder is above, the title of the response
	// is below.
	build, ok := tt.Find("参数")
	if !ok {
		t.Fatalf("找不到请求区的标签：%q", tt.Texts())
	}
	res, ok := tt.Find("响应")
	if !ok {
		t.Fatalf("找不到响应区的标题：%q", tt.Texts())
	}
	if res.Y <= build.Y {
		t.Errorf("响应不在请求的下面：请求 y=%.0f，响应 y=%.0f", build.Y, res.Y)
	}
	// The divider takes a share of the room, and the user can drag it.
	before := st.SplitPercent.Peek()
	if before <= 0 || before >= 100 {
		t.Errorf("上下分栏的比例不对：%.0f", before)
	}
	div, ok := tt.Find("响应分割线")
	if !ok {
		t.Fatalf("找不到上下分栏的分割条：%q", tt.Texts())
	}
	mid := div.Center()
	tt.Drag(mid, ui.Point{X: mid.X, Y: mid.Y - 120})
	tt.Frame()
	after := st.SplitPercent.Peek()
	if after >= before {
		t.Errorf("分割条拖不动：拖之前 %.0f，拖之后 %.0f", before, after)
	}
}

// TestTheRunTellsTheUserAtOnce checks that a run shows that it began,
// without waiting for the last request to come back.
func TestTheRunTellsTheUserAtOnce(t *testing.T) {
	// A server that answers only when the test says so, so the run is
	// still going when the window is looked at.
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.NewCollection("测试")
	st.Collection.Set("测试")
	st.NewRequest("问候", "")
	st.DraftURL.Set(srv.URL + "/ping")
	st.Save()

	st.RunCollection(context.Background())
	tt.Frame()

	if !st.Running.Peek() {
		t.Error("点了之后没有开始跑")
	}
	if st.Panel.Peek() != "runner" {
		t.Errorf("结果面板没有立刻打开：%q", st.Panel.Peek())
	}
	if !tt.HasText("运行中") {
		t.Errorf("窗口没有说它在跑：%q", tt.Texts())
	}
	close(release)
}

// TestTheRunButtonIsGreyedOut checks that the button to run the whole
// collection cannot be used for now: it is there, but greyed out.
func TestTheRunButtonIsGreyedOut(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	if !tt.HasText("跑集合") {
		t.Fatalf("工具栏里没有跑集合按钮：%q", tt.Texts())
	}
	// Clicking it does nothing: no run begins.
	if err := tt.Click("跑集合"); err == nil {
		t.Log("按钮可以点到，但什么也没发生")
	}
	tt.Frame()
	if st.Running.Peek() {
		t.Error("点了一下就跑起来了，这个按钮应该用不了")
	}
	if st.Panel.Peek() == "runner" {
		t.Error("点了一下就打开了结果面板，这个按钮应该用不了")
	}
}

// TestTheToolbarShowsTheEnvironment checks that the button to the
// environments is called 环境, and that the history is gone for good.
func TestTheToolbarShowsTheEnvironment(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	texts := tt.Texts()
	if !contains(texts, "环境") {
		t.Errorf("工具栏里没有环境按钮：%q", texts)
	}
	if contains(texts, "环境变量") {
		t.Errorf("工具栏里还写着环境变量：%q", texts)
	}
	if contains(texts, "历史") {
		t.Errorf("工具栏里还有历史：%q", texts)
	}
}

// TestTheSendTellsTheUserAtOnce checks that clicking the send button shows
// that the request is on its way.
func TestTheSendTellsTheUserAtOnce(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	// A server that answers only when the test says so, so the request is
	// still on its way when the window is looked at.
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	st.DraftURL.Set(srv.URL + "/ping")
	if err := tt.Click("发送"); err != nil {
		t.Fatalf("点不到发送按钮：%v", err)
	}
	tt.Frame()

	if !st.Sending.Peek() {
		t.Error("点了之后没有开始发")
	}
	if !tt.HasText("发送中") {
		t.Errorf("窗口没有说它在发：%q", tt.Texts())
	}
	close(release)
}

// TestDraggingShowsWhereTheRequestWouldGo checks that, while a request
// is being dragged over another one, the app says whether it would go
// above it or below it: the user sees where it lands before letting go.
func TestDraggingShowsWhereTheRequestWouldGo(t *testing.T) {
	st := newTestState(t)
	w, reqs, _, _, _, _, _, _ := st.Services()
	if err := w.CreateCollection("c"); err != nil {
		t.Fatalf("建不了集合：%v", err)
	}
	if _, err := reqs.New("c", "", "一"); err != nil {
		t.Fatalf("建不了请求：%v", err)
	}
	if _, err := reqs.New("c", "", "二"); err != nil {
		t.Fatalf("建不了请求：%v", err)
	}
	st.Refresh()
	st.Expanded.Add("c")
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()
	handle, ok := tt.Find("⋮⋮")
	if !ok {
		t.Fatalf("树里没有拖动的手柄：%q", tt.Texts())
	}
	target, ok := tt.Find("请求 二")
	if !ok {
		t.Fatalf("树里没有第二个请求：%q", tt.Texts())
	}
	// The request is taken and moved over the upper half of the other
	// one, but not let go yet.
	tt.PressButton(ui.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2}, 0, 1)
	tt.MoveTo(ui.Point{X: target.X + target.W/2, Y: target.Y + 1})
	tt.Frame()
	hint := st.DropHint.Peek()
	if hint.Path == "" {
		t.Fatal("拖动的时候没有说出会落在哪里")
	}
	if !hint.Before {
		t.Fatal("指针在上面的一半，应该是落在上面")
	}
	// The lower half says the other thing.
	tt.MoveTo(ui.Point{X: target.X + target.W/2, Y: target.Y + target.H - 1})
	tt.Frame()
	hint = st.DropHint.Peek()
	if hint.Before {
		t.Fatal("指针在下面的一半，应该是落在下面")
	}
	tt.ReleaseButton(ui.Point{X: target.X + target.W/2, Y: target.Y + target.H - 1}, 0)
}

// TestTheSidebarTextStaysOnOneLine checks that a long name in the
// sidebar does not wrap: the name stays on one line, so the tree keeps
// its shape when the sidebar is narrow.
func TestTheSidebarTextStaysOnOneLine(t *testing.T) {
	st := newTestState(t)
	w, reqs, _, _, _, _, _, _ := st.Services()
	if err := w.CreateCollection("c"); err != nil {
		t.Fatalf("建不了集合：%v", err)
	}
	name := "一个很长的请求名字用来把侧栏挤窄看看它会不会换行"
	if _, err := reqs.New("c", "", name); err != nil {
		t.Fatalf("建不了请求：%v", err)
	}
	st.Refresh()
	st.Expanded.Add("c")
	st.SidebarWidth.Set(200)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()
	r, ok := tt.Find("请求 " + name)
	if !ok {
		t.Fatalf("树里没有那个请求：%q", tt.Texts())
	}
	// One line of text is not much taller than the text itself; a name
	// that wrapped would be much taller.
	if r.H > 30 {
		t.Fatalf("名字换行了，行高是 %v", r.H)
	}
	// The name keeps its width: the tree grows sideways instead of
	// squeezing the text, so the sidebar can be scrolled sideways.
	if r.W <= 200 {
		t.Fatalf("名字被挤窄了，宽度是 %v", r.W)
	}
	// And the sidebar really scrolls sideways, so the whole name can be
	// seen.
	before := tt.Image()
	tt.Scroll(ui.Point{X: 100, Y: 300}, 120, 0)
	tt.Frame()
	after := tt.Image()
	if sameSideways(before, after) {
		t.Logf("没有横向变化")
		for y := 0; y < 200; y++ {
			for x := 0; x < 260; x++ {
				i := before.PixOffset(x, y)
				j := after.PixOffset(x, y)
				if before.Pix[i] != after.Pix[j] {
					t.Logf("第一个差别在 %d,%d", x, y)
					break
				}
			}
		}
		t.Fatal("侧栏不能横向滚动")
	}
}

// TestTheUndefinedVariablesAreToldBeforeSending checks that the
// variables the request uses and that nothing defines are told in the
// builder, before the request is sent.
func TestTheUndefinedVariablesAreToldBeforeSending(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)

	st.DraftURL.Set("{{url_prefix}}/identity/users")
	st.RefreshMissing()
	tt.Frame()

	if !tt.HasText("没有定义") {
		t.Errorf("窗口没有说哪个变量没有定义：%q", tt.Texts())
	}
	// The variable is the one the request uses.
	if names := st.Missing.Peek(); len(names) != 1 || names[0] != "url_prefix" {
		t.Errorf("说的变量不对：%v", names)
	}
}

// TestThePickedRowFillsTheSidebar checks that the row picked in the
// tree is picked along the whole width of the sidebar: the gray of the
// picked row reaches the edge of the sidebar, so the row does not look
// cut off after its name.
func TestThePickedRowFillsTheSidebar(t *testing.T) {
	st := newTestState(t)
	w, _, _, _, _, _, _, _ := st.Services()
	if err := w.CreateCollection("c"); err != nil {
		t.Fatalf("建不了集合：%v", err)
	}
	st.Refresh()
	st.SidebarWidth.Set(240)
	st.Selected.Set("c")
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	r, ok := tt.Find("集合 c")
	if !ok {
		t.Fatalf("树里没有那个集合：%q", tt.Texts())
	}
	img := tt.Image()
	y := int(r.Y + r.H/2)
	last := -1
	for x := 0; x < 240; x++ {
		i := img.PixOffset(x, y)
		if img.Pix[i] == 0x4A && img.Pix[i+1] == 0x53 && img.Pix[i+2] == 0x61 {
			last = x
		}
	}
	// The sidebar is 240 wide, and its border takes two of them: the
	// picked row has to reach the last point inside it.
	if last < 230 {
		t.Fatalf("选中的那一行只到 %d，没有到侧栏的边上", last)
	}
}

// sameSideways says whether the left part of the window looks the same
// in the two pictures: if it does, nothing moved sideways.
func sameSideways(a, b *image.RGBA) bool {
	if a == nil || b == nil {
		return true
	}
	for y := 0; y < a.Rect.Dy() && y < b.Rect.Dy(); y++ {
		for x := 0; x < 200 && x < a.Rect.Dx() && x < b.Rect.Dx(); x++ {
			i := a.PixOffset(x, y)
			j := b.PixOffset(x, y)
			if a.Pix[i] != b.Pix[j] || a.Pix[i+1] != b.Pix[j+1] || a.Pix[i+2] != b.Pix[j+2] {
				return false
			}
		}
	}
	return true
}
