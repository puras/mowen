package ui

import (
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
			ui.Button("新建").OnClick(func() { st.Panel.Set("new") })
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
			ui.Text(c).Style(s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(colText), s.Padding(6, 8)))
		})
		ui.Divider()
		collectionTree(st)
	})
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
			ui.Text(n.Name).Style(s.Of(s.FontSize(13), s.TextColor(colTextMuted)))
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
