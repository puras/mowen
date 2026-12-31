package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"mowen/internal/app"
	"mowen/internal/model"
)

// newTarget is where the new item goes and what it is.
type newTarget struct {
	Collection string
	Folder     string
	Kind       string // "request", "folder" or "collection"
}

// renameTarget is the thing that is being renamed, and where it is.
type renameTarget struct {
	Collection string
	Path       string
}

// State is everything the window shows. It lives as long as the app does,
// so every pane shares it, and it is made of signals: when one changes, the
// elements that read it follow, and nothing else is laid out again.
type State struct {
	App *app.App

	// The workspace and what is in it.
	Workspace    *ui.Signal[string]
	Collections  *ui.Signal[[]string]
	Tree         *ui.Signal[[]model.TreeNode]
	Collection   *ui.Signal[string]
	Env          *ui.Signal[string]
	Environments *ui.Signal[[]model.Environment]

	// EnvEdit is the environment whose variables are being edited,
	// and EnvRows are those variables, with a line for each of them.
	EnvEdit *ui.Signal[string]
	EnvRows *ui.Signal[[]envrow]

	// Expanded is what of the tree is open: the paths of the folders
	// that show what is in them.
	Expanded *ui.Set[string]

	// The request being edited.
	Request  *ui.Signal[model.Request]
	Path     *ui.Signal[string]
	Selected *ui.Signal[string]
	Dirty    *ui.Signal[bool]
	Response *ui.Signal[model.Response]
	Asserts  *ui.Signal[[]model.AssertionResult]
	Missing  *ui.Signal[[]string]
	Sending  *ui.Signal[bool]

	// Beautify says whether the JSON that came back is laid out over
	// many lines and colored, so that it can be read. It is on to
	// begin with, and the user turns it off when they want the raw
	// text.
	Beautify *ui.Signal[bool]

	// RequestCollection is the collection the request being edited is
	// in. It is not always the collection in use: the tree shows them
	// all at once, and the request the user opens may be in another.
	RequestCollection *ui.Signal[string]

	// The runner.
	Report  *ui.Signal[model.RunReport]
	Results *ui.Signal[[]model.RunResult]
	Pending *ui.Signal[[]model.RunResult]
	Running *ui.Signal[bool]

	// The AI.
	AIOutput    *ui.Signal[string]
	AIStreaming *ui.Signal[bool]

	// The panels the user opens.
	Panel   *ui.Signal[string] // "", "settings", "runner", "ai", "import", "env", "new", "welcome"
	Toast   *ui.Signal[string]
	Palette *command.State

	// WelcomeName is the name the user gives the first workspace.
	WelcomeName *ui.Signal[string]

	// SplitPercent is how much of the room the request builder takes; the
	// response takes the rest. The user drags the divider to change it.
	SplitPercent *ui.Signal[float32]

	// SidebarWidth is how wide the sidebar is. The user drags the
	// divider between it and the panels to change it, and the width is
	// kept for the next session.
	SidebarWidth *ui.Signal[float32]

	// DropHint is where a request would go if it were let go now: the
	// request it is over, and whether it goes above it or below it.
	// The tree reads it to draw the line that says where the request
	// would land.
	DropHint *ui.Signal[dropHint]

	// The item the user is making: in which collection, in which folder,
	// and whether it is a request or a folder.
	NewIn     *ui.Signal[newTarget]
	NameOpen  *ui.Signal[bool]
	NameText  *ui.Signal[string]
	NameTitle *ui.Signal[string]
	NameMode  *ui.Signal[string] // "new", "rename" or "env"
	RenameIn  *ui.Signal[renameTarget]

	// EnvRenameIn is the environment being renamed.
	EnvRenameIn *ui.Signal[string]

	// The confirmation of a thing that cannot be undone.
	ConfirmOpen *ui.Signal[bool]
	ConfirmText *ui.Signal[string]
	confirmDo   func()

	// The tabs of the request builder.
	Tab *ui.Signal[int]

	// The parts of the request being edited, as the text the fields hold.
	DraftMethod *ui.Signal[string]
	DraftURL    *ui.Signal[string]
	DraftBody   *ui.Signal[string]
	BodyType    *ui.Signal[string]

	// The tables of the builder: the parameters, the headers and the
	// assertions. Every line keeps its own signal, so the text the user
	// typed stays in its field while the table changes.
	Params     *ui.Signal[[]row]
	Headers    *ui.Signal[[]row]
	Assertions *ui.Signal[[]arow]

	// The signals of the lines, by the ID of the line and the name of the
	// field.
	cells map[string]*ui.Signal[string]
	flags map[string]*ui.Signal[bool]

	mu  sync.Mutex
	seq int

	// ctx is the window's context, taken while the view is made. A
	// goroutine posts what it did to the window with it.
	ctx *ui.Context
}

// Post runs what a goroutine did on the main thread, so the signals it
// changes belong to the window.
func (s *State) Post(fn func()) {
	s.mu.Lock()
	c := s.ctx
	s.mu.Unlock()
	if c == nil {
		fn()
		return
	}
	c.Post(fn)
}

// setContext keeps the window's context, for the goroutines the app runs.
func (s *State) setContext(c *ui.Context) {
	s.mu.Lock()
	s.ctx = c
	s.mu.Unlock()
}

// NewState returns the state of a window, with the workspace opened.
func NewState(a *app.App) *State {
	s := &State{App: a}
	s.Workspace = ui.NewSignal("")
	s.DropHint = ui.NewSignal(dropHint{})
	s.WelcomeName = ui.NewSignal("mowen")
	s.Collections = ui.NewSignalFunc([]string(nil), func(a, b []string) bool {
		return strings.Join(a, "\x00") == strings.Join(b, "\x00")
	})
	s.Tree = ui.NewSignalFunc([]model.TreeNode(nil), nil)
	s.Collection = ui.NewSignal("")
	s.Expanded = ui.NewSet[string]()
	s.Env = ui.NewSignal("")
	s.Environments = ui.NewSignalFunc([]model.Environment(nil), nil)
	s.EnvEdit = ui.NewSignal("")
	s.EnvRows = ui.NewSignalFunc([]envrow(nil), nil)
	s.Request = ui.NewSignalFunc(model.Request{
		Method: "GET",
		Body:   model.Body{Type: model.BodyNone},
		Auth:   model.Auth{Type: model.AuthNone},
	}, nil)
	s.Path = ui.NewSignal("")
	s.Selected = ui.NewSignal("")
	s.RequestCollection = ui.NewSignal("")
	s.Dirty = ui.NewSignal(false)
	s.Response = ui.NewSignalFunc(model.Response{}, nil)
	s.Asserts = ui.NewSignalFunc([]model.AssertionResult(nil), nil)
	s.Missing = ui.NewSignalFunc([]string(nil), nil)
	s.Sending = ui.NewSignal(false)
	s.Beautify = ui.NewSignal(true)
	s.Report = ui.NewSignalFunc(model.RunReport{}, nil)
	s.Results = ui.NewSignalFunc([]model.RunResult(nil), nil)
	s.Pending = ui.NewSignalFunc([]model.RunResult(nil), nil)
	s.Running = ui.NewSignal(false)
	s.AIOutput = ui.NewSignal("")
	s.AIStreaming = ui.NewSignal(false)
	s.Panel = ui.NewSignal("")
	s.Toast = ui.NewSignal("")
	s.SplitPercent = ui.NewSignal(float32(55))
	s.SidebarWidth = ui.NewSignal(sidebarWidth(a))
	s.NewIn = ui.NewSignal(newTarget{})
	s.NameOpen = ui.NewSignal(false)
	s.NameText = ui.NewSignal("")
	s.NameTitle = ui.NewSignal("新建")
	s.NameMode = ui.NewSignal("new")
	s.RenameIn = ui.NewSignal(renameTarget{})
	s.EnvRenameIn = ui.NewSignal("")
	s.ConfirmOpen = ui.NewSignal(false)
	s.ConfirmText = ui.NewSignal("")
	s.Palette = command.NewState()
	s.Palette.Label = "命令"
	s.Tab = ui.NewSignal(0)
	s.DraftMethod = ui.NewSignal("GET")
	s.DraftURL = ui.NewSignal("")
	s.DraftBody = ui.NewSignal("")
	s.BodyType = ui.NewSignal(model.BodyNone)
	s.Params = ui.NewSignalFunc([]row(nil), nil)
	s.Headers = ui.NewSignalFunc([]row(nil), nil)
	s.Assertions = ui.NewSignalFunc([]arow(nil), nil)
	s.cells = map[string]*ui.Signal[string]{}
	s.flags = map[string]*ui.Signal[bool]{}
	// A request starts with the headers nearly every API wants, there to
	// be changed or turned off, and with the empty lines the tables are
	// typed in.
	s.Headers.Set(s.withBlanks(s.toRows(model.DefaultHeaders())))
	s.syncCells(s.Headers.Peek())
	s.Params.Set(s.withBlanks(nil))
	return s
}

// sidebarWidth is how wide the sidebar was the last time the app was
// open: the user may have dragged it, and the width they chose is
// theirs.
func sidebarWidth(a *app.App) float32 {
	w := a.SidebarWidth()
	if w < 200 || w > 460 {
		return 240
	}
	return w
}

// setDropHint says where a request would go if it were let go now: the
// line goes above the row when the pointer is in its upper half, and
// below it when the pointer is in the lower half.
func (s *State) setDropHint(path string, at ui.Point, row ui.Element) {
	before := true
	if b := row.Bounds(); b.H > 0 {
		before = at.Y < b.Y+b.H/2
	}
	s.DropHint.Set(dropHint{Path: path, Before: before})
}

// SortByTime forgets the order the user gave to a folder, so that what
// is in it shows by the time it was added again.
func (s *State) SortByTime(collection, folder string) {
	_, reqs, _, _, _, _, _, _ := s.Services()
	if err := reqs.SortByTime(collection, folder); err != nil {
		s.Toast.Set("排不了：" + err.Error())
		return
	}
	s.Refresh()
	s.Toast.Set("按添加时间排好了")
}

// ReorderRequest puts a request where the user dropped it: the order of
// the requests in a folder is the user's, not the app's.
func (s *State) ReorderRequest(dragged dragReq, target model.TreeNode, at ui.Point, row ui.Element) {
	if dragged.Collection != target.Collection {
		s.Toast.Set("只能在同一个集合里排序")
		return
	}
	dir := folderOf(dragged.Path)
	if dir != folderOf(target.Path) {
		s.Toast.Set("只能在同一个文件夹里排序")
		return
	}
	// Where it was let go: above the row it was let go over, or below.
	before := true
	if b := row.Bounds(); b.H > 0 {
		before = at.Y < b.Y+b.H/2
	}
	children := s.folderChildren(dragged.Collection, dir)
	moved := filepath.Base(dragged.Path)
	names := make([]string, 0, len(children))
	for _, c := range children {
		if c.Type == model.NodeRequest {
			names = append(names, filepath.Base(c.Path))
			continue
		}
		names = append(names, c.Name)
	}
	rest := make([]string, 0, len(names))
	for _, n := range names {
		if n != moved {
			rest = append(rest, n)
		}
	}
	if len(rest) == len(names) {
		return
	}
	out := reorderNames(names, moved, filepath.Base(target.Path), before)
	if out == nil {
		return
	}
	_, reqs, _, _, _, _, _, _ := s.Services()
	if err := reqs.Reorder(dragged.Collection, dir, out); err != nil {
		s.Toast.Set("排不了：" + err.Error())
		return
	}
	s.Refresh()
}

// reorderNames puts the entry that was moved where it was dropped: above
// the entry it was dropped on, or below it. The names are the ones on
// disk, and the moved one is taken out of them first.
func reorderNames(names []string, moved, target string, before bool) []string {
	rest := make([]string, 0, len(names))
	found := false
	for _, n := range names {
		if n == moved {
			found = true
			continue
		}
		rest = append(rest, n)
	}
	if !found {
		return nil
	}
	at := indexOf(rest, target)
	if at < 0 {
		return nil
	}
	if !before {
		at++
	}
	out := make([]string, 0, len(names))
	out = append(out, rest[:at]...)
	out = append(out, moved)
	out = append(out, rest[at:]...)
	return out
}

// folderChildren returns what is in a folder of a collection, in the
// order the tree shows it.
func (s *State) folderChildren(collection, dir string) []model.TreeNode {
	for _, node := range s.Tree.Peek() {
		if node.Type != model.NodeCollection || node.Name != collection {
			continue
		}
		if dir == "" {
			return node.Children
		}
		for _, child := range node.Children {
			if child.Type == model.NodeFolder && child.Path == dir {
				return child.Children
			}
		}
	}
	return nil
}

// folderOf is the folder a path is in, empty for the root of a
// collection.
func folderOf(path string) string {
	dir := filepath.Dir(path)
	if dir == "." {
		return ""
	}
	return dir
}

// indexOf tells where a name is in a list, -1 when it is not in it.
func indexOf(list []string, name string) int {
	for i, n := range list {
		if n == name {
			return i
		}
	}
	return -1
}

// nextID gives a line an ID of its own, so the table keeps it while it
// changes.
func (s *State) nextID() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	return s.seq
}

// cellSignal returns the signal of one field, making it the first time it
// is asked for.
func (s *State) cellSignal(key string) *ui.Signal[string] {
	s.mu.Lock()
	defer s.mu.Unlock()
	sig, ok := s.cells[key]
	if !ok {
		sig = ui.NewSignal("")
		s.cells[key] = sig
	}
	return sig
}

// CellSignal returns the signal of one field of one line of the parameters
// or the headers.
func (s *State) CellSignal(id int, field string) *ui.Signal[string] {
	return s.cellSignal("row:" + itoa(id) + ":" + field)
}

// ACellSignal returns the signal of one field of one assertion.
func (s *State) ACellSignal(id int, field string) *ui.Signal[string] {
	return s.cellSignal("assert:" + itoa(id) + ":" + field)
}

// EnabledSignal returns the signal of the box that turns a line on and off.
func (s *State) EnabledSignal(id int) *ui.Signal[bool] {
	key := "row:" + itoa(id) + ":enabled"
	s.mu.Lock()
	defer s.mu.Unlock()
	sig, ok := s.flags[key]
	if !ok {
		sig = ui.NewSignal(true)
		s.flags[key] = sig
	}
	return sig
}

// AEnabledSignal returns the signal of the box that turns an assertion on
// and off.
func (s *State) AEnabledSignal(id int) *ui.Signal[bool] {
	key := "assert:" + itoa(id) + ":enabled"
	s.mu.Lock()
	defer s.mu.Unlock()
	sig, ok := s.flags[key]
	if !ok {
		sig = ui.NewSignal(true)
		s.flags[key] = sig
	}
	return sig
}

// SetParams writes the parameters of the request.
func (s *State) SetParams(rows []row) {
	s.Params.Set(rows)
	s.syncCells(rows)
	s.syncRequest()
	s.Dirty.Set(true)
}

// SetHeaders writes the headers of the request.
func (s *State) SetHeaders(rows []row) {
	s.Headers.Set(rows)
	s.syncCells(rows)
	s.syncRequest()
	s.Dirty.Set(true)
}

// SetAssertions writes the assertions of the request.
func (s *State) SetAssertions(rows []arow) {
	s.Assertions.Set(rows)
	for _, a := range rows {
		s.ACellSignal(a.ID, "type").Set(a.Type)
		s.ACellSignal(a.ID, "operator").Set(a.Operator)
		s.ACellSignal(a.ID, "path").Set(a.Path)
		s.ACellSignal(a.ID, "value").Set(a.Value)
		s.AEnabledSignal(a.ID).Set(a.Enabled)
	}
	s.syncRequest()
	s.Dirty.Set(true)
}

// EnvCellSignal returns the signal of one field of one variable of the
// environment being edited.
func (s *State) EnvCellSignal(id int, field string) *ui.Signal[string] {
	return s.cellSignal("envrow:" + itoa(id) + ":" + field)
}

// syncCells puts the text of the lines into the signals of their fields,
// so a request that was loaded shows what it holds. A field that holds
// what it should is left alone: a field that is set again under the
// user's hands takes the caret away.
func (s *State) syncCells(rows []row) {
	for _, r := range rows {
		if s.CellSignal(r.ID, "key").Peek() != r.Key {
			s.CellSignal(r.ID, "key").Set(r.Key)
		}
		if s.CellSignal(r.ID, "value").Peek() != r.Value {
			s.CellSignal(r.ID, "value").Set(r.Value)
		}
		s.EnabledSignal(r.ID).Set(r.Enabled)
	}
}

// syncEnvCells puts the variables of an environment into the signals of
// their fields, so an environment that was loaded shows what it holds.
func (s *State) syncEnvCells(rows []envrow) {
	for _, r := range rows {
		if s.EnvCellSignal(r.ID, "key").Peek() != r.Key {
			s.EnvCellSignal(r.ID, "key").Set(r.Key)
		}
		if s.EnvCellSignal(r.ID, "value").Peek() != r.Value {
			s.EnvCellSignal(r.ID, "value").Set(r.Value)
		}
	}
}

// syncRequest copies what the builder holds into the request.
func (s *State) syncRequest() {
	req := s.Request.Peek()
	req.Method = s.DraftMethod.Peek()
	req.URL = s.DraftURL.Peek()
	req.Body.Type = s.BodyType.Peek()
	req.Body.Content = s.DraftBody.Peek()
	req.Params = make([]model.KeyValue, 0, len(s.Params.Peek()))
	for _, r := range s.Params.Peek() {
		// An empty line is one of the lines the table shows ready to be
		// typed in, not a parameter of the request.
		if r.Key == "" && r.Value == "" {
			continue
		}
		req.Params = append(req.Params, model.KeyValue{Key: r.Key, Value: r.Value, Enabled: r.Enabled})
	}
	req.Headers = make([]model.KeyValue, 0, len(s.Headers.Peek()))
	for _, r := range s.Headers.Peek() {
		if r.Key == "" && r.Value == "" {
			continue
		}
		req.Headers = append(req.Headers, model.KeyValue{Key: r.Key, Value: r.Value, Enabled: r.Enabled})
	}
	req.Assertions = make([]model.Assertion, 0, len(s.Assertions.Peek()))
	for _, a := range s.Assertions.Peek() {
		req.Assertions = append(req.Assertions, model.Assertion{
			Type: a.Type, Operator: a.Operator, Path: a.Path, Value: a.Value, Enabled: a.Enabled,
		})
	}
	s.Request.Set(req)
}

// Services returns the services of the app, so a pane asks them for what
// it shows.
func (s *State) Services() (app.Workspace, app.Requests, app.Environments, app.HTTP, app.RunnerService, app.AI, app.ImportExport, app.Desktop) {
	a := s.App
	return app.Workspace{App: a}, app.Requests{App: a}, app.Environments{App: a},
		app.HTTP{App: a}, app.RunnerService{App: a},
		app.AI{App: a}, app.ImportExport{App: a}, app.Desktop{App: a}
}

// Refresh reloads what the window shows from the workspace on disk.
func (s *State) Refresh() {
	w, _, envs, _, _, _, _, _ := s.Services()
	cols := w.Collections()
	s.Collections.Set(cols)
	s.Environments.Set(envs.List())
	s.Env.Set(envs.Current())
	// The variables shown are those of the environment being edited;
	// when none is chosen yet, it is the one in use.
	if s.EnvEdit.Peek() == "" {
		s.EditEnvVars(envs.Current())
	}
	// The tree holds every collection: they are its roots.
	if tree, err := w.TreeAll(); err == nil {
		s.Tree.Set(tree)
	}
	col := s.Collection.Peek()
	if col != "" && !contains(cols, col) {
		// The collection in use is gone: another one takes its place.
		col = ""
	}
	if col == "" && len(cols) > 0 {
		col = cols[0]
		s.Collection.Set(col)
	}
}

// contains says whether the list holds the name.
func contains(list []string, name string) bool {
	for _, n := range list {
		if n == name {
			return true
		}
	}
	return false
}

// OpenWorkspace opens the workspace of the last session. When there is
// none, the app asks the user to make one instead of making a default
// behind their back.
func (s *State) OpenWorkspace() {
	w, _, _, _, _, _, _, _ := s.Services()
	path := w.LastWorkspace()
	if path == "" {
		// Nothing yet: the welcome panel asks the user what they want.
		s.Panel.Set("welcome")
		return
	}
	if !w.Exists(path) {
		// The workspace of the last session is gone. Do not make a new
		// one behind the back of the user: ask again.
		s.Toast.Set("上次的工作区不在了，重新挑一个吧")
		s.Panel.Set("welcome")
		return
	}
	if err := w.Open(path); err != nil {
		s.Toast.Set("打不开工作区：" + err.Error())
		return
	}
	_ = w.Remember()
	s.Workspace.Set(w.Root())
	s.Refresh()
	s.expandAll()
}

// ChooseWorkspaceFolder asks the user for a folder and puts its path in
// the box of the welcome panel, so the workspace can be made there.
func (s *State) ChooseWorkspaceFolder() {
	_, _, _, _, _, _, _, desktop := s.Services()
	path, err := desktop.PickFolder(context.Background(), "选一个文件夹做工作区")
	if err != nil {
		s.Toast.Set("选不了：" + err.Error())
		return
	}
	if path == "" {
		return
	}
	s.WelcomeName.Set(path)
}

// CreateWorkspace makes a new workspace with the name the user gave it.
// The workspace is empty, unless the user asked for the sample one.
func (s *State) CreateWorkspace(sample bool) {
	w, _, _, _, _, _, _, _ := s.Services()
	path, err := w.HomePath(s.WelcomeName.Peek())
	if err != nil {
		s.Toast.Set("不知道工作区放哪：" + err.Error())
		return
	}
	if err := w.Create(path, sample); err != nil {
		s.Toast.Set("建不了工作区：" + err.Error())
		return
	}
	_ = w.Remember()
	s.Workspace.Set(w.Root())
	s.Panel.Set("")
	s.Refresh()
	s.expandAll()
	s.Toast.Set("工作区好了：" + w.Root())
}

// OpenExistingWorkspace asks the user for a workspace folder and opens
// it.
func (s *State) OpenExistingWorkspace() {
	w, _, _, _, _, _, _, desktop := s.Services()
	path, err := desktop.ChooseWorkspace(context.Background())
	if err != nil {
		s.Toast.Set("打不开：" + err.Error())
		return
	}
	if err := w.Open(path); err != nil {
		s.Toast.Set("打不开：" + err.Error())
		return
	}
	_ = w.Remember()
	s.Workspace.Set(w.Root())
	s.Panel.Set("")
	s.Refresh()
	s.expandAll()
	s.Toast.Set("工作区：" + w.Root())
}

// expandAll opens every collection of the tree: what is in them is
// what the user came to see.
func (s *State) expandAll() {
	for _, c := range s.Collections.Peek() {
		s.Expanded.Add(c)
	}
}

// SelectCollection takes a collection as the one in use. What is open
// in the other collections stays open: the tree shows them all.
func (s *State) SelectCollection(name string) {
	s.Collection.Set(name)
	s.Refresh()
}

// nodeKey tells two nodes of the tree apart: the collection a node is
// in, and its path in it.
func nodeKey(collection, path string) string {
	if collection == path {
		return collection
	}
	return collection + "/" + path
}

// LoadRequest opens a request of the tree in the builder.
func (s *State) LoadRequest(collection, path string) {
	_, reqs, _, _, _, _, _, _ := s.Services()
	req, err := reqs.Load(collection, path)
	if err != nil {
		s.Toast.Set("读不了请求：" + err.Error())
		return
	}
	s.Request.Set(req)
	s.Path.Set(path)
	s.RequestCollection.Set(collection)
	s.Selected.Set(nodeKey(collection, path))
	s.DraftMethod.Set(req.Method)
	s.DraftURL.Set(req.URL)
	s.DraftBody.Set(req.Body.Content)
	s.BodyType.Set(req.Body.Type)
	s.Params.Set(s.withBlanks(s.toRows(req.Params)))
	s.Headers.Set(s.withBlanks(s.toRows(req.Headers)))
	s.Assertions.Set(s.toARows(req.Assertions))
	s.syncCells(s.Params.Peek())
	s.syncCells(s.Headers.Peek())
	for _, a := range s.Assertions.Peek() {
		s.ACellSignal(a.ID, "type").Set(a.Type)
		s.ACellSignal(a.ID, "operator").Set(a.Operator)
		s.ACellSignal(a.ID, "path").Set(a.Path)
		s.ACellSignal(a.ID, "value").Set(a.Value)
		s.AEnabledSignal(a.ID).Set(a.Enabled)
	}
	s.Dirty.Set(false)
	// The request that is open may use variables that nothing
	// defines: they are told right away.
	s.RefreshMissing()
}

// toRows turns the key and value rows of a request into the rows of the
// builder, each with an ID of its own.
func (s *State) toRows(items []model.KeyValue) []row {
	out := make([]row, 0, len(items))
	for _, kv := range items {
		out = append(out, row{ID: s.nextID(), Key: kv.Key, Value: kv.Value, Enabled: kv.Enabled})
	}
	return out
}

// withBlanks returns the rows of a table with the empty lines the user
// types in below them. The lines are part of the table, so they can be
// deleted like any other, and they are not part of the request until
// something is typed in them. They are not made up again once one of
// them is used: the table keeps the size the user left it at.
func (s *State) withBlanks(rows []row) []row {
	out := append([]row(nil), rows...)
	for i := 0; i < blankRows; i++ {
		out = append(out, row{ID: s.nextID(), Enabled: true})
	}
	return out
}

// toARows turns the assertions of a request into the rows of the builder.
func (s *State) toARows(items []model.Assertion) []arow {
	out := make([]arow, 0, len(items))
	for _, a := range items {
		out = append(out, arow{
			ID: s.nextID(), Type: a.Type, Operator: a.Operator,
			Path: a.Path, Value: a.Value, Enabled: a.Enabled,
		})
	}
	return out
}

// Collect gathers what the builder holds into one request.
func (s *State) Collect() model.Request {
	s.syncRequest()
	return s.Request.Peek()
}

// RefreshMissing tells which variables the request being edited uses
// and that nothing defines, so the user is told before sending, and
// not after the request has failed.
func (s *State) RefreshMissing() {
	_, _, _, http, _, _, _, _ := s.Services()
	s.Missing.Set(http.Missing(s.Collect()))
}

// FormatBody lays the body of the request being edited out over many
// lines, when it is JSON. The text stays the user's: the variables in
// it are put back as they were.
func (s *State) FormatBody() {
	text, ok := formatJSON(s.DraftBody.Peek())
	if !ok {
		s.Toast.Set("这还不是 JSON，摊不开")
		return
	}
	s.DraftBody.Set(text)
	s.Dirty.Set(true)
	s.RefreshMissing()
}

// Save writes the request being edited to the workspace. It goes to
// the collection the request is in, not to the collection in use.
func (s *State) Save() {
	_, reqs, _, _, _, _, _, _ := s.Services()
	col := s.RequestCollection.Peek()
	if col == "" {
		col = s.Collection.Peek()
	}
	path := s.Path.Peek()
	if path == "" {
		s.Toast.Set("这个请求还没有保存路径")
		return
	}
	if err := reqs.Save(col, path, s.Collect()); err != nil {
		s.Toast.Set("保存失败：" + err.Error())
		return
	}
	s.Dirty.Set(false)
	s.Toast.Set("已保存")
	s.Refresh()
}

// Send runs the request being edited and shows what came back.
func (s *State) Send(ctx context.Context) {
	_, _, _, http, _, _, _, _ := s.Services()
	req := s.Collect()
	s.Sending.Set(true)
	go func() {
		result, err := http.Send(ctx, req)
		s.Post(func() {
			s.Sending.Set(false)
			if err != nil {
				s.Response.Set(model.Response{Error: err.Error()})
				s.Toast.Set("请求失败：" + err.Error())
				return
			}
			s.Response.Set(result.Response)
			s.Asserts.Set(result.Assertions)
			s.Missing.Set(result.Missing)
		})
	}()
}

// RunCollection sends every request of the collection in use.
func (s *State) RunCollection(ctx context.Context) {
	_, _, _, _, runner, _, _, _ := s.Services()
	col := s.Collection.Peek()
	if col == "" {
		s.Toast.Set("先选一个集合")
		return
	}
	// The panel opens right away, so the user sees the run begin instead of
	// waiting for the last request to come back.
	s.Running.Set(true)
	s.Results.Set(nil)
	s.Pending.Set(nil)
	s.Report.Set(model.RunReport{})
	s.Panel.Set("runner")
	go func() {
		// The requests to run are known before the first answer comes
		// back, so the window can say what it is about to do.
		if entries, err := runner.Entries(col, ""); err == nil {
			pending := make([]model.RunResult, 0, len(entries))
			for _, e := range entries {
				pending = append(pending, model.RunResult{Name: e.Name, Path: e.Path})
			}
			s.Post(func() { s.Pending.Set(pending) })
		}
		report, err := runner.Run(ctx, col, "")
		s.Post(func() {
			s.Running.Set(false)
			s.Pending.Set(nil)
			if err != nil {
				s.Toast.Set("运行失败：" + err.Error())
				return
			}
			s.Report.Set(report)
			s.Results.Set(report.Results)
			s.Toast.Set(fmt.Sprintf("跑完 %d 条，通过 %d 条", report.Total, report.Passed))
		})
	}()
}
