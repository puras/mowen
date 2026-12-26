package ui

import (
	"path/filepath"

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
			ui.Text(st.Workspace).Style(s.Of(s.FontSize(11), s.TextColor(colTextMuted))).Label("工作区路径")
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
		ui.Select(cur, names).Style(s.Of(s.Width(s.Fill))).OnChange(func() {
			_, _, envs, _, _, _, _, _, _ := st.Services()
			_ = envs.Use(cur.Peek())
			st.Refresh()
		})
	})
}

// collections is the tree of the collection in use.
func collections(st *State) {
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Gap(8))).Children(func() {
		ui.Text("集合").Style(styLabel)
		ui.Spacer()
		ui.Text(st.Collection).Style(s.Of(s.FontSize(11), s.TextColor(colAccent))).Label("当前集合")
	})
	ui.ScrollView().Style(styScroll).Children(func() {
		cols := st.Collections
		ui.For(cols, func(c string) string { return c }, func(c string) {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
				ui.Text(c).Style(s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(colText), s.Grow(1), s.Cursor(s.CursorPointer))).
					OnClick(func() { st.SelectCollection(c) })
				addButton(st, c, "")
			})
		})
		ui.Divider()
		collectionTree(st)
	})
}

// addButton is the little plus at the right of a collection or a folder:
// it makes a request or a folder right there, where the user is looking.
func addButton(st *State, collection, folder string) {
	menu := func(m *ui.Menu) {
		m.Item("新建请求").OnClick(func() { st.AskNew(collection, folder, "request") })
		m.Item("新建文件夹").OnClick(func() { st.AskNew(collection, folder, "folder") })
	}
	where := collection
	if folder != "" {
		where = folder
	}
	ui.Button("+").Label("在 " + where + " 里新建").
		Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted), s.Padding(2, 6))).
		PopoverMenuButton(menu)
}

// collectionTree is the tree of the requests of the collection in use.
// Choosing a request in it opens that request in the builder.
func collectionTree(st *State) {
	tree := st.Tree
	selected := st.Selected
	ui.Tree(tree,
		func(n model.TreeNode) string { return n.Path },
		func(n model.TreeNode) []model.TreeNode { return n.Children },
		func(n model.TreeNode, row ui.TreeRow) {
			if n.Type == model.NodeRequest {
				ui.Row().Style(s.Gap(8)).Children(func() {
					ui.Text(n.Method).Style(s.Of(s.FontSize(10), s.TextColor(methodColor(n.Method)), s.Width(44)))
					ui.Text(n.Name).Style(s.Of(s.FontSize(13), s.TextColor(colText)))
				})
				return
			}
			// A folder can hold more, so the little plus sits at its right.
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
				ui.Text(n.Name).Style(s.Of(s.FontSize(13), s.TextColor(colTextMuted), s.Grow(1)))
				addButton(st, st.Collection.Peek(), parentFolder(n.Path))
			})
		},
	).Select(selected).
		RowLabel(func(n model.TreeNode) string { return n.Name })

	// The tree keeps what was chosen, and the request it names is opened
	// in the builder.
	ui.Watch(selected.Get, func(path, prev string) {
		if path == "" || path == prev {
			return
		}
		node := findNode(st.Tree.Peek(), path)
		if node == nil || node.Type != model.NodeRequest {
			return
		}
		st.LoadRequest(st.Collection.Peek(), path)
	})
}

// parentFolder is the folder a node of the tree sits in, empty when it
// sits at the root of the collection.
func parentFolder(path string) string {
	parent := filepath.Dir(path)
	if parent == "." || parent == "/" {
		return ""
	}
	return parent
}

// findNode finds the node of a path in the tree of a collection.
func findNode(nodes []model.TreeNode, path string) *model.TreeNode {
	for i := range nodes {
		if nodes[i].Path == path {
			return &nodes[i]
		}
		if found := findNode(nodes[i].Children, path); found != nil {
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
