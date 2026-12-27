package ui

import (
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// sidebar is the tree of the collections, with the way into the other
// panels below it. The environment is not here: it belongs to the whole
// workspace, not to a collection, so it lives in the toolbar.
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
		ui.Divider()
		collections(st)
		ui.Divider()
		newCollectionButton(st)
	})
}

// newCollectionButton is the way to make a collection: a quiet dashed line
// at the foot of the sidebar. It says what it does without shouting over
// the tree above it, and it wakes up when the pointer is on it.
func newCollectionButton(st *State) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Padding(7, 10),
		s.Radius(6),
		s.Gap(8),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(s.Transparent),
		s.BorderWidth(1),
		s.BorderStyle(s.Dashed),
		s.BorderColor(colBorder),
		s.Hover(s.Background(colSurfaceAlt), s.BorderColor(colAccent)),
	)).Children(func() {
		ui.Text("+").Style(s.Of(s.FontSize(14), s.TextColor(colAccent)))
		ui.Text("新建集合").Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
	}).OnClick(func() { st.AskNew("", "", "collection") })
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
	// The tree can be wider than the sidebar, so the sidebar scrolls
	// sideways as well as down: a narrow sidebar does not turn the
	// names into two lines, it lets you scroll to read them.
	ui.ScrollView().Style(s.Of(s.Height(s.Fill), s.Grow(1), s.Overflow(s.ScrollBoth))).Children(func() {
		// A workspace that is new is empty: say so, and say what to do.
		ui.Show(func() bool { return len(st.Collections.Get()) == 0 }, func() {
			ui.Text("还没有集合。点下面的「新建集合」。").
				Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted), s.Padding(8, 10)))
		})
		collectionTree(st)
	})
}

// dragReq is what a request drags: the request, and where it is.
type dragReq struct {
	Collection string
	Path       string // the path of the request in its collection
}

// dropHint is where a request would go if it were let go now: the
// request it is over, and whether it goes above it or below it.
type dropHint struct {
	Path   string
	Before bool
}

// nameWidth guesses how wide a name is on the screen, in the font the
// tree uses: the tree has to know how much room the names need, so it
// can be wider than the sidebar and scroll sideways.
func nameWidth(name string) float32 {
	w := float32(0)
	for _, r := range name {
		if r >= 0x1100 {
			// Chinese and other wide letters take about a whole
			// character of the 13px font.
			w += 13.5
		} else {
			w += 7.5
		}
	}
	return w
}

// treeNeededWidth is how wide the tree has to be for every name in it
// to show whole: the icons, the method, the indent and the padding of
// the rows are counted too.
func treeNeededWidth(nodes []model.TreeNode, depth int) float32 {
	w := float32(0)
	for _, n := range nodes {
		row := nameWidth(n.Name) + float32(depth)*20
		switch n.Type {
		case model.NodeRequest:
			// The drag handle, the method and the gaps around them.
			row += 94
		default:
			// The icon of a collection or a folder, and the gaps.
			row += 40
		}
		if row > w {
			w = row
		}
		if cw := treeNeededWidth(n.Children, depth+1); cw > w {
			w = cw
		}
	}
	return w
}

// collectionRow is the row of a collection: it is the root of its part
// of the tree, and it is told apart from what is in it.
func collectionRow(st *State, n model.TreeNode) {
	name := n.Name
	ui.Row().Style(s.Of(s.Width(s.MaxContent), s.MinWidth(s.Fill), s.Gap(6))).Children(func() {
		ui.Text("▣").Style(s.Of(s.FontSize(12), s.TextColor(colAccent)))
		ui.Text(name).Style(s.Of(
			s.FontSize(13),
			s.FontWeight(s.Semibold),
			s.TextColor(colText),
			s.SingleLine(true),
			s.Shrink(0),
			s.Grow(1),
		)).Label("集合 " + name)
	}).PopoverMenu(func(m *ui.Menu) {
		m.Item("新建请求").OnClick(func() { st.AskNew(name, "", "request") })
		m.Item("新建文件夹").OnClick(func() { st.AskNew(name, "", "folder") })
		m.Separator()
		m.Item("按添加时间排序").OnClick(func() { st.SortByTime(name, "") })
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
	treeView := ui.Tree(tree,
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
				// The whole row is the handle: the user takes the
				// request from where it is and puts it somewhere
				// else. The marks at the start of the row say so.
				var row ui.Element
				ui.Column().Style(s.Of(s.MinWidth(s.Fill))).Children(func() {
					// The line above the row says that the request
					// would go above it.
					ui.Show(func() bool {
						hint := st.DropHint.Get()
						return hint.Path == n.Path && hint.Before
					}, func() {
						ui.Box().Style(s.Of(s.Height(2), s.Background(colAccent)))
					})
					row = ui.Row().Style(s.Of(s.Width(s.MaxContent), s.MinWidth(s.Fill), s.Gap(6))).Children(func() {
						ui.Text("⋮⋮").Style(s.Of(
							s.FontSize(11),
							s.TextColor(colTextMuted),
							s.Cursor(s.CursorPointer),
						))
						ui.Text(n.Method).Style(s.Of(
							s.FontSize(10), s.TextColor(methodColor(n.Method)), s.Width(52),
						))
						ui.Text(n.Name).Style(s.Of(
							s.FontSize(13), s.TextColor(colText), s.SingleLine(true), s.Shrink(0),
						)).Label("请求 " + n.Name)
					})
					row.Drag(dragReq{Collection: col, Path: n.Path})
					row.OnDrop(func(v dragReq, at ui.Point) {
						st.ReorderRequest(v, n, at, row)
					})
					// While the request is dragged over the row, the
					// line says where it would go.
					row.OnDragOver(func(v dragReq, over bool) {
						if !over {
							st.DropHint.Set(dropHint{})
							return
						}
						st.DropHint.Set(dropHint{Path: n.Path})
					})
					row.OnDragMove(func(v dragReq, at ui.Point) {
						st.setDropHint(n.Path, at, row)
					})
					row.OnDragging(func(dragging bool) {
						if !dragging {
							st.DropHint.Set(dropHint{})
						}
					})
					row.PopoverMenu(func(m *ui.Menu) {
						m.Item("重命名").OnClick(func() { st.AskRename(col, n.Path) })
						m.Item("复制一份").OnClick(func() { st.CopyEntry(col, n.Path) })
						m.Separator()
						m.Item("删除").Danger().OnClick(func() {
							st.AskConfirm("删掉请求「"+n.Name+"」？", func() {
								st.DeleteEntry(col, n.Path)
							})
						})
					})
					// The line below the row says that the request
					// would go below it.
					ui.Show(func() bool {
						hint := st.DropHint.Get()
						return hint.Path == n.Path && !hint.Before
					}, func() {
						ui.Box().Style(s.Of(s.Height(2), s.Background(colAccent)))
					})
				})
				return
			}
			// A folder holds more, so the menu of it can make more, and
			// what it makes goes inside it.
			folder := n.Path
			ui.Row().Style(s.Of(s.Width(s.MaxContent), s.MinWidth(s.Fill), s.Gap(4))).Children(func() {
				ui.Text(n.Name).Style(s.Of(s.FontSize(13), s.TextColor(colTextMuted), s.SingleLine(true), s.Shrink(0), s.Grow(1))).Label("文件夹 " + n.Name)
			}).PopoverMenu(func(m *ui.Menu) {
				m.Item("新建请求").OnClick(func() { st.AskNew(col, folder, "request") })
				m.Item("新建文件夹").OnClick(func() { st.AskNew(col, folder, "folder") })
				m.Separator()
				m.Item("重命名").OnClick(func() { st.AskRename(col, n.Path) })
				m.Item("复制一份").OnClick(func() { st.CopyEntry(col, n.Path) })
				m.Item("按添加时间排序").OnClick(func() { st.SortByTime(col, folder) })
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
	// The tree is as wide as the sidebar, or as wide as the names in it
	// need, whichever is more: a picked row is then picked along the
	// whole width, and a long name scrolls sideways instead of being
	// cut off. The sidebar's border takes two points off its width.
	treeView.Style(s.Of(s.Width(s.Fill), s.MinWidth(func() float32 {
		return max(treeNeededWidth(tree.Get(), 0), st.SidebarWidth.Get()-2)
	})))
	// The row that is picked shows in a gray, not in the green of the
	// accent: the accent says what works, not what is chosen.
	treeView.SelectionColor(colSelection)
	treeView.SelectionTextColor(colText)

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
		return colMethodGet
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
