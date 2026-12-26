package ui

import (
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// sidebar is the tree of the collections, with the environment in use above
// it and the way into the other panels below it.
func sidebar(st *State) {
	ui.Column().Style(stySidebar).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(10), s.Gap(8))).Children(func() {
			ui.Text("工作区").Style(styLabel)
			ui.Spacer()
			// Only the name of the folder is shown: the whole path is
			// long and says little here. Hovering shows it whole, and
			// clicking opens the place where the workspace is changed.
			ui.Text(func() string { return folderName(st.Workspace.Get()) }).
				Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted), s.SingleLine(true), s.Ellipsis("…"), s.Cursor(s.CursorPointer))).
				Tooltip(st.Workspace).Label("工作区路径").
				OnClick(func() { st.Panel.Set("settings") })
		})
		envPicker(st)
		ui.Divider()
		collections(st)
		ui.Divider()
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(8), s.Gap(6))).Children(func() {
			ui.Button("新建集合").OnClick(func() { st.AskNew("", "", "collection") })
			ui.Button("环境").OnClick(func() { st.Panel.Set("env") })
		})
	})
}

// envPicker chooses the environment in use.
func envPicker(st *State) {
	cur := st.Env
	names := func() []string {
		out := make([]string, 0, len(st.Environments.Get()))
		for _, e := range st.Environments.Get() {
			out = append(out, e.Name)
		}
		if len(out) == 0 {
			out = []string{"（无环境）"}
		}
		return out
	}
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Gap(8))).Children(func() {
		ui.Text("环境").Style(styLabel)
		ui.Select(cur, names).Style(s.Of(s.Width(170), s.MaxWidth(170))).OnChange(func() {
			_, _, envs, _, _, _, _, _, _ := st.Services()
			_ = envs.Use(cur.Peek())
			st.Refresh()
		})
	})
}

// folderName is the name of the folder a path points at: the last part
// of it, which is what the user calls it.
func folderName(path string) string {
	path = strings.TrimRight(path, "/")
	if path == "" {
		return "还没有"
	}
	return filepath.Base(path)
}

// collections is the tree of the workspace: the collections are its
// roots, and what is in a collection hangs under it.
func collections(st *State) {
	ui.ScrollView().Style(styScroll).Children(func() {
		// A workspace that is new is empty: say so, and say what to do.
		ui.Show(func() bool { return len(st.Collections.Get()) == 0 }, func() {
			ui.Text("还没有集合。点下面的「新建集合」。").
				Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted), s.Padding(8, 10)))
		})
		collectionTree(st)
	})
}

// collectionRow is the row of a collection: it is the root of its part
// of the tree, and it is told apart from what is in it.
func collectionRow(st *State, n model.TreeNode) {
	name := n.Name
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
		ui.Text("▣").Style(s.Of(s.FontSize(12), s.TextColor(colAccent)))
		ui.Text(name).Style(s.Of(
			s.FontSize(13),
			s.FontWeight(s.Semibold),
			s.TextColor(colText),
			// The collection in use is the one that is lit.
			s.When(func() bool { return st.Collection.Get() == name }, s.TextColor(colAccent)),
			s.Grow(1),
		)).Label("集合 " + name)
	}).PopoverMenu(func(m *ui.Menu) {
		m.Item("新建请求").OnClick(func() { st.AskNew(name, "", "request") })
		m.Item("新建文件夹").OnClick(func() { st.AskNew(name, "", "folder") })
		m.Separator()
		m.Item("删除集合").Danger().OnClick(func() {
			st.AskConfirm("删掉集合「"+name+"」和里面的所有东西？", func() {
				st.DeleteCollection(name)
			})
		})
	})
}

// collectionTree is the tree of the workspace: the collections are its
// roots, and what is in a collection hangs under it. Choosing a request
// in it opens that request in the builder.
func collectionTree(st *State) {
	tree := st.Tree
	selected := st.Selected
	ui.Tree(tree,
		func(n model.TreeNode) string { return nodeKey(n.Collection, n.Path) },
		func(n model.TreeNode) []model.TreeNode { return n.Children },
		func(n model.TreeNode, row ui.TreeRow) {
			if n.Type == model.NodeCollection {
				collectionRow(st, n)
				return
			}
			// What is in a collection knows the collection it is in.
			col := n.Collection
			if n.Type == model.NodeRequest {
				ui.Row().Style(s.Gap(8)).Children(func() {
					ui.Text(n.Method).Style(s.Of(s.FontSize(10), s.TextColor(methodColor(n.Method)), s.Width(44)))
					ui.Text(n.Name).Style(s.Of(s.FontSize(13), s.TextColor(colText))).Label("请求 " + n.Name)
				}).PopoverMenu(func(m *ui.Menu) {
					m.Item("重命名").OnClick(func() { st.AskRename(col, n.Path) })
					m.Item("复制一份").OnClick(func() { st.CopyEntry(col, n.Path) })
					m.Separator()
					m.Item("删除").Danger().OnClick(func() {
						st.AskConfirm("删掉请求「"+n.Name+"」？", func() {
							st.DeleteEntry(col, n.Path)
						})
					})
				})
				return
			}
			// A folder holds more, so the menu of it can make more, and
			// what it makes goes inside it.
			folder := n.Path
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
				ui.Text(n.Name).Style(s.Of(s.FontSize(13), s.TextColor(colTextMuted), s.Grow(1))).Label("文件夹 " + n.Name)
			}).PopoverMenu(func(m *ui.Menu) {
				m.Item("新建请求").OnClick(func() { st.AskNew(col, folder, "request") })
				m.Item("新建文件夹").OnClick(func() { st.AskNew(col, folder, "folder") })
				m.Separator()
				m.Item("重命名").OnClick(func() { st.AskRename(col, n.Path) })
				m.Item("复制一份").OnClick(func() { st.CopyEntry(col, n.Path) })
				m.Item("删除").Danger().OnClick(func() {
					st.AskConfirm("删掉文件夹「"+n.Name+"」和里面的所有东西？", func() {
						st.DeleteEntry(col, n.Path)
					})
				})
			})
		},
	).Select(selected).
		RowLabel(func(n model.TreeNode) string { return n.Name }).
		Expanded(st.Expanded).
		OnActivate(func(n model.TreeNode) {
			// A double click on a folder or a collection opens it or
			// closes it.
			if n.Type == model.NodeFolder || n.Type == model.NodeCollection {
				st.Expanded.Toggle(nodeKey(n.Collection, n.Path))
			}
		})

	// The tree keeps what was chosen: a collection becomes the one in
	// use, a request is opened in the builder.
	ui.Watch(selected.Get, func(key, prev string) {
		if key == "" || key == prev {
			return
		}
		node := findNode(st.Tree.Peek(), key)
		if node == nil {
			return
		}
		if node.Type == model.NodeCollection {
			st.SelectCollection(node.Name)
			return
		}
		if node.Type != model.NodeRequest {
			return
		}
		st.LoadRequest(node.Collection, node.Path)
	})
}

// findNode finds the node of a key in the tree.
func findNode(nodes []model.TreeNode, key string) *model.TreeNode {
	for i := range nodes {
		if nodeKey(nodes[i].Collection, nodes[i].Path) == key {
			return &nodes[i]
		}
		if found := findNode(nodes[i].Children, key); found != nil {
			return found
		}
	}
	return nil
}

// methodColor gives each method its own color.
func methodColor(method string) s.Color {
	switch method {
	case "GET":
		return colAccent
	case "POST":
		return s.Hex("#4C9AFF")
	case "PUT":
		return s.Hex("#F5A524")
	case "DELETE":
		return colDanger
	case "PATCH":
		return s.Hex("#A78BFA")
	default:
		return colTextMuted
	}
}
