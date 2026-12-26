package app

import (
	"context"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

// Desktop service: the parts of the app that belong to the desktop.
type Desktop struct{ App *App }

// ChooseWorkspace asks the user for a workspace folder and opens it.
func (d Desktop) ChooseWorkspace(ctx context.Context) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:            mygo.CallerWindow(ctx),
		Title:             "选择 MoWen 工作区",
		Directory:         true,
		CreateDirectories: true,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	path := paths[0]
	if err := d.App.store.Open(path); err != nil {
		return "", err
	}
	if err := d.App.store.Seed(); err != nil {
		return "", err
	}
	_ = d.App.workspaceRemember()
	return path, nil
}

// PickFolder asks the user for a folder and returns its path. It does
// not open anything: the caller decides what to do with the folder.
func (d Desktop) PickFolder(ctx context.Context, title string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:            mygo.CallerWindow(ctx),
		Title:             title,
		Directory:         true,
		CreateDirectories: true,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// SaveFile asks the user where to write a file and writes it.
func (d Desktop) SaveFile(ctx context.Context, name, content string) (string, error) {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      mygo.CallerWindow(ctx),
		Title:       "保存文件",
		DefaultPath: name,
	})
	if err != nil || path == "" {
		return "", err
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// FileContent is a file the user opened.
type FileContent struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// OpenFile asks the user for a file and reads it.
func (d Desktop) OpenFile(ctx context.Context) (FileContent, error) {
	out := FileContent{}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.CallerWindow(ctx),
		Title:  "打开文件",
		Filters: []mygo.FileFilter{
			{Name: "所有文件", Extensions: []string{"*"}},
			{Name: "JSON", Extensions: []string{"json"}},
			{Name: "YAML", Extensions: []string{"yaml", "yml"}},
			{Name: "HAR", Extensions: []string{"har"}},
		},
	})
	if err != nil || len(paths) == 0 {
		return out, err
	}
	path := paths[0]
	data, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	out.Name = filepath.Base(path)
	out.Content = string(data)
	return out, nil
}

// workspaceRemember stores the workspace path for the next session.
func (a *App) workspaceRemember() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".mowen")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "workspace"), []byte(a.store.Root()), 0o644)
}
