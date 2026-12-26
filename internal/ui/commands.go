package ui

import (
	"context"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// Commands gives the commands the palette of the window shows: the panels
// of the app, and the things it does.
func (s *State) Commands() []command.Item {
	return []command.Item{
		{ID: "send", Title: "发送请求", Keywords: "send go run", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyEnter}},
		{ID: "save", Title: "保存请求", Keywords: "save write", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}},
		{ID: "run", Title: "跑集合", Keywords: "run collection test", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyR}},
		{ID: "new", Title: "新建请求", Keywords: "new request collection", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyN}},
		{ID: "ai", Title: "AI 辅助", Keywords: "ai assistant docs"},
		{ID: "runner", Title: "运行结果", Keywords: "runner report result"},
		{ID: "import", Title: "导入导出", Keywords: "import export curl har openapi"},
		{ID: "history", Title: "历史", Keywords: "history recent"},
		{ID: "env", Title: "环境", Keywords: "environment variables"},
		{ID: "settings", Title: "设置", Keywords: "settings preferences", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyComma}},
	}
}

// RunCommand does what the command of the palette stands for.
func (s *State) RunCommand(id string) {
	switch id {
	case "send":
		s.Send(context.Background())
	case "save":
		s.Save()
	case "run":
		s.RunCollection(context.Background())
	case "new":
		s.AskNew(s.Collection.Peek(), "", "request")
	case "ai":
		s.Panel.Set("ai")
	case "runner":
		s.Panel.Set("runner")
	case "import":
		s.Panel.Set("import")
	case "history":
		s.Panel.Set("history")
	case "env":
		s.Panel.Set("env")
	case "settings":
		s.Panel.Set("settings")
	}
}
