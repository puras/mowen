package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"mowen/internal/model"
)

// RunAI asks the model for one of its tasks and shows the answer as it
// comes.
func (s *State) RunAI(ctx context.Context, task string) {
	_, _, _, _, _, _, aiSvc, _, _ := s.Services()
	req := s.Collect()
	resp := s.Response.Peek()
	s.AIOutput.Set("")
	s.AIStreaming.Set(true)
	go func() {
		err := aiSvc.StreamTo(ctx, task, req, resp, "", func(text string) error {
			s.Post(func() { s.AIOutput.Set(s.AIOutput.Peek() + text) })
			return nil
		})
		s.Post(func() {
			s.AIStreaming.Set(false)
			if err != nil {
				s.Toast.Set("AI 没能完成：" + err.Error())
			}
		})
	}()
}

// UseAIAssertions asks the model for assertions and puts them into the
// builder.
func (s *State) UseAIAssertions(ctx context.Context) {
	_, _, _, _, _, _, aiSvc, _, _ := s.Services()
	req := s.Collect()
	resp := s.Response.Peek()
	go func() {
		list, err := aiSvc.SuggestAssertions(ctx, req, resp)
		s.Post(func() {
			if err != nil {
				s.Toast.Set("AI 没能给出断言：" + err.Error())
				return
			}
			rows := make([]arow, 0, len(list))
			for _, a := range list {
				rows = append(rows, arow{
					ID: s.nextID(), Type: a.Type, Operator: a.Operator,
					Path: a.Path, Value: a.Value, Enabled: true,
				})
			}
			s.SetAssertions(rows)
			s.Panel.Set("")
			s.Toast.Set(fmt.Sprintf("加了 %d 条断言", len(rows)))
		})
	}()
}

// WriteAIDoc writes what the model said into the docs of the workspace.
func (s *State) WriteAIDoc() {
	_, _, _, _, _, _, _, ie, _ := s.Services()
	out := s.AIOutput.Peek()
	if strings.TrimSpace(out) == "" {
		s.Toast.Set("AI 还没有输出")
		return
	}
	name := fmt.Sprintf("ai-%s.md", strings.ReplaceAll(s.DraftURL.Peek(), "/", "-"))
	if len(name) > 80 {
		name = name[:80]
	}
	path, err := ie.WriteDoc(name, out)
	if err != nil {
		s.Toast.Set("写不了文档：" + err.Error())
		return
	}
	s.Toast.Set("已写入 " + path)
}

// ImportText brings requests in from text the user pasted.
func (s *State) ImportText(ctx context.Context, kind, text string) {
	_, _, _, _, _, _, _, ie, _ := s.Services()
	col := s.Collection.Peek()
	if col == "" {
		s.Toast.Set("先选一个集合")
		return
	}
	switch kind {
	case "curl":
		req, err := ie.ImportCurl(text)
		if err != nil {
			s.Toast.Set("读不懂 curl：" + err.Error())
			return
		}
		s.applyImported(col, req)
	case "har":
		list, err := ie.ImportHAR(text)
		if err != nil {
			s.Toast.Set("读不懂 HAR：" + err.Error())
			return
		}
		for _, r := range list {
			s.applyImported(col, r)
		}
		s.Toast.Set(fmt.Sprintf("导入了 %d 条请求", len(list)))
	case "openapi":
		list, err := ie.ImportOpenAPI(text)
		if err != nil {
			s.Toast.Set("读不懂 OpenAPI：" + err.Error())
			return
		}
		for _, r := range list {
			s.applyImported(col, r)
		}
		s.Toast.Set(fmt.Sprintf("导入了 %d 条请求", len(list)))
	}
	s.Refresh()
}

// ImportFromFile brings requests in from a file the user chose.
func (s *State) ImportFromFile(ctx context.Context, kind string) {
	_, _, _, _, _, _, _, _, desktop := s.Services()
	file, err := desktop.OpenFile(ctx)
	if err != nil {
		s.Toast.Set("打不开文件：" + err.Error())
		return
	}
	s.ImportText(ctx, kind, file.Content)
}

// applyImported puts one imported request into the builder.
func (s *State) applyImported(collection string, req model.Request) {
	_, reqs, _, _, _, _, _, _, _ := s.Services()
	name := req.URL
	if name == "" {
		name = "导入的请求"
	}
	if i := strings.LastIndexByte(name, '/'); i >= 0 && i+1 < len(name) {
		name = name[i+1:]
	}
	path := name + ".json"
	saved, err := reqs.New(collection, "", name)
	if err != nil {
		s.Toast.Set("存不了：" + err.Error())
		return
	}
	saved.Method = req.Method
	saved.URL = req.URL
	saved.Headers = req.Headers
	saved.Params = req.Params
	saved.Body = req.Body
	saved.Auth = req.Auth
	saved.Assertions = req.Assertions
	if err := reqs.Save(collection, path, saved); err != nil {
		s.Toast.Set("存不了：" + err.Error())
		return
	}
	s.LoadRequest(collection, path)
}

// ExportCollection writes the collection in use to a file.
func (s *State) ExportCollection() {
	_, _, _, _, _, _, _, ie, _ := s.Services()
	col := s.Collection.Peek()
	text, err := ie.ExportCollection(col)
	if err != nil {
		s.Toast.Set("导不出：" + err.Error())
		return
	}
	s.saveText(col+".json", text)
}

// ExportOpenAPI writes the collection in use as an OpenAPI document.
func (s *State) ExportOpenAPI() {
	_, _, _, _, _, _, _, ie, _ := s.Services()
	col := s.Collection.Peek()
	text, err := ie.ExportOpenAPI(col)
	if err != nil {
		s.Toast.Set("导不出：" + err.Error())
		return
	}
	s.saveText(col+".openapi.json", text)
}

// ExportMarkdown writes the collection in use as a document.
func (s *State) ExportMarkdown() {
	_, _, _, _, _, _, _, ie, _ := s.Services()
	col := s.Collection.Peek()
	text, err := ie.ExportMarkdown(col)
	if err != nil {
		s.Toast.Set("导不出：" + err.Error())
		return
	}
	s.saveText(col+".md", text)
}

// saveText writes some text to a file the user chooses.
func (s *State) saveText(name, text string) {
	_, _, _, _, _, _, _, _, desktop := s.Services()
	path, err := desktop.SaveFile(context.Background(), name, text)
	if err != nil {
		s.Toast.Set("存不了：" + err.Error())
		return
	}
	s.Toast.Set("已写入 " + path)
}

// NewRequest makes a request in the collection in use and opens it.
func (s *State) NewRequest(name, folder string) {
	s.NewRequestIn(s.Collection.Peek(), folder, name)
}

// NewRequestIn makes a request in a given collection and opens it. The
// collection in use becomes that one, so the tree shows the new request.
func (s *State) NewRequestIn(collection, folder, name string) {
	_, reqs, _, _, _, _, _, _, _ := s.Services()
	if collection == "" {
		s.Toast.Set("先选一个集合")
		return
	}
	if strings.TrimSpace(name) == "" {
		s.Toast.Set("先给它起个名字")
		return
	}
	req, err := reqs.New(collection, folder, name)
	if err != nil {
		s.Toast.Set("建不了：" + err.Error())
		return
	}
	s.Panel.Set("")
	s.Collection.Set(collection)
	path := filepath.Join(folder, name+".json")
	s.LoadRequest(collection, path)
	s.Request.Set(req)
	s.Refresh()
	s.Selected.Set(nodeKey(collection, path))
	if folder != "" {
		// The folder it went into is opened, so the user sees it.
		s.Expanded.Add(nodeKey(collection, folder))
	}
	s.Toast.Set("已建请求 " + name)
}

// AskNew opens the box that asks what the new item is called. The item
// goes where the user asked for it: in that collection, in that folder.
func (s *State) AskNew(collection, folder, kind string) {
	s.NewIn.Set(newTarget{Collection: collection, Folder: folder, Kind: kind})
	s.NameText.Set("")
	title := "新建请求"
	switch kind {
	case "folder":
		title = "新建文件夹"
	case "collection":
		title = "新建集合"
	}
	s.NameTitle.Set(title)
	s.NameMode.Set("new")
	s.NameOpen.Set(true)
}

// MakeNew makes the item the user named in the box.
func (s *State) MakeNew() {
	switch s.NameMode.Peek() {
	case "rename":
		s.MakeRename()
		return
	case "env":
		s.MakeRenameEnv()
		return
	}
	target := s.NewIn.Peek()
	name := strings.TrimSpace(s.NameText.Peek())
	if name == "" {
		s.Toast.Set("先给它起个名字")
		return
	}
	switch target.Kind {
	case "folder":
		s.NewFolderIn(target.Collection, target.Folder, name)
	case "collection":
		s.NewCollection(name)
	default:
		s.NewRequestIn(target.Collection, target.Folder, name)
	}
	s.NameOpen.Set(false)
}

// AskRename opens the box that asks what the request or the folder is
// called now.
func (s *State) AskRename(collection, path string) {
	s.RenameIn.Set(renameTarget{Collection: collection, Path: path})
	s.NameText.Set("")
	s.NameTitle.Set("重命名")
	s.NameMode.Set("rename")
	s.NameOpen.Set(true)
}

// MakeRename gives the request or the folder the name in the box.
func (s *State) MakeRename() {
	target := s.RenameIn.Peek()
	name := strings.TrimSpace(s.NameText.Peek())
	if name == "" {
		s.Toast.Set("先给它起个名字")
		return
	}
	w, _, _, _, _, _, _, _, _ := s.Services()
	// A request is a file, so its new name keeps the .json at the end.
	newName := name
	if strings.HasSuffix(target.Path, ".json") {
		newName = name + ".json"
	}
	newPath, err := w.RenameEntry(target.Collection, target.Path, newName)
	if err != nil {
		s.Toast.Set("改不了名字：" + err.Error())
		return
	}
	s.NameOpen.Set(false)
	s.Refresh()
	if s.Selected.Peek() == nodeKey(target.Collection, target.Path) {
		s.Selected.Set("")
		s.LoadRequest(target.Collection, newPath)
	}
	s.Toast.Set("已改名为 " + name)
}

// AskRenameEnv opens the box that asks what the environment is called
// now. Its name is in the box already, so only the part that changes
// has to be typed.
func (s *State) AskRenameEnv(name string) {
	s.EnvRenameIn.Set(name)
	s.NameText.Set(name)
	s.NameTitle.Set("重命名环境")
	s.NameMode.Set("env")
	s.NameOpen.Set(true)
}

// MakeRenameEnv gives the environment the name in the box, with its
// variables and its secrets.
func (s *State) MakeRenameEnv() {
	old := s.EnvRenameIn.Peek()
	name := strings.TrimSpace(s.NameText.Peek())
	if name == "" {
		s.Toast.Set("先给它起个名字")
		return
	}
	if name == old {
		s.NameOpen.Set(false)
		return
	}
	// Two environments of one name would be one environment.
	for _, e := range s.Environments.Peek() {
		if e.Name == name {
			s.Toast.Set("已经有叫「" + name + "」的环境了")
			return
		}
	}
	_, _, envSvc, _, _, _, _, _, _ := s.Services()
	if err := envSvc.Rename(old, name); err != nil {
		s.Toast.Set("改不了名字：" + err.Error())
		return
	}
	// The environment being edited keeps being edited, under its new
	// name.
	if s.EnvEdit.Peek() == old {
		s.EnvEdit.Set(name)
	}
	s.NameOpen.Set(false)
	s.Refresh()
	s.EditEnvVars(name)
	s.Toast.Set("已改名为 " + name)
}

// CopyEntry puts a copy of a request or a folder beside it.
func (s *State) CopyEntry(collection, path string) {
	w, _, _, _, _, _, _, _, _ := s.Services()
	if _, err := w.CopyEntry(collection, path, ""); err != nil {
		s.Toast.Set("复制不了：" + err.Error())
		return
	}
	s.Refresh()
	s.Toast.Set("已复制一份")
}

// DeleteEntry removes a request or a folder from the collection.
func (s *State) DeleteEntry(collection, path string) {
	w, _, _, _, _, _, _, _, _ := s.Services()
	if err := w.DeleteEntry(collection, path); err != nil {
		s.Toast.Set("删不掉：" + err.Error())
		return
	}
	if s.Selected.Peek() == nodeKey(collection, path) {
		s.Selected.Set("")
		s.Request.Set(model.Request{})
	}
	s.Expanded.Delete(nodeKey(collection, path))
	s.Refresh()
	s.Toast.Set("已删除")
}

// DeleteCollection removes a collection and everything in it.
func (s *State) DeleteCollection(name string) {
	w, _, _, _, _, _, _, _, _ := s.Services()
	if err := w.DeleteCollection(name); err != nil {
		s.Toast.Set("删不掉：" + err.Error())
		return
	}
	if s.Collection.Peek() == name {
		s.Collection.Set("")
	}
	s.Refresh()
	s.Toast.Set("已删除集合 " + name)
}

// AskConfirm asks the user to be sure before a thing that cannot be
// undone is done.
func (s *State) AskConfirm(text string, do func()) {
	s.ConfirmText.Set(text)
	s.confirmDo = do
	s.ConfirmOpen.Set(true)
}

// Confirm does the thing the user was asked about.
func (s *State) Confirm() {
	s.ConfirmOpen.Set(false)
	if s.confirmDo != nil {
		s.confirmDo()
		s.confirmDo = nil
	}
}

// NewCollection makes a collection in the workspace.
func (s *State) NewCollection(name string) {
	w, _, _, _, _, _, _, _, _ := s.Services()
	if strings.TrimSpace(name) == "" {
		s.Toast.Set("先给它起个名字")
		return
	}
	if err := w.CreateCollection(name); err != nil {
		s.Toast.Set("建不了：" + err.Error())
		return
	}
	s.Panel.Set("")
	s.Collection.Set(name)
	s.Refresh()
	// A collection that is new is open: the user wants to see it.
	s.Expanded.Add(name)
	s.Toast.Set("已建集合 " + name)
}

// NewFolder makes a folder in the collection in use.
func (s *State) NewFolder(name, parent string) {
	s.NewFolderIn(s.Collection.Peek(), parent, name)
}

// NewFolderIn makes a folder in a given collection, under a parent folder.
func (s *State) NewFolderIn(collection, parent, name string) {
	w, _, _, _, _, _, _, _, _ := s.Services()
	if collection == "" {
		s.Toast.Set("先选一个集合")
		return
	}
	if strings.TrimSpace(name) == "" {
		s.Toast.Set("先给它起个名字")
		return
	}
	if _, err := w.CreateFolder(collection, parent, name); err != nil {
		s.Toast.Set("建不了：" + err.Error())
		return
	}
	s.Panel.Set("")
	s.Collection.Set(collection)
	s.Refresh()
	if parent != "" {
		// The folder it went into is opened, so the user sees it.
		s.Expanded.Add(nodeKey(collection, parent))
	}
	s.Toast.Set("已建文件夹 " + name)
}

// NewEnvironment makes an environment in the workspace.
func (s *State) NewEnvironment() {
	_, _, envSvc, _, _, _, _, _, _ := s.Services()
	// The name is one of its own, so a new environment never writes
	// over the variables of another one.
	name := "新环境"
	for i := 2; ; i++ {
		if _, err := envSvc.Load(name); err != nil {
			break
		}
		name = "新环境 " + itoa(i)
	}
	env := model.Environment{Name: name}
	if err := envSvc.Save(env); err != nil {
		s.Toast.Set("建不了：" + err.Error())
		return
	}
	s.Refresh()
	// The variables of the new environment are shown, so they can be
	// written right away.
	s.EditEnvVars(name)
	s.Toast.Set("已建环境")
}
