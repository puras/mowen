package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// welcomePane is what the app shows when there is no workspace yet. It
// asks the user to make one, instead of making a default behind their
// back: the workspace is the user's own folder, and they should say
// where it is.
//
// The folder can be named by hand or picked with the folder chooser of
// the system, the way the other apps do it.
func welcomePane(st *State) {
	// The path the workspace will have, as the user types it.
	where := func() string {
		w, _, _, _, _, _, _, _ := st.Services()
		path, err := w.HomePath(st.WelcomeName.Get())
		if err != nil {
			return "还没说工作区在哪"
		}
		return "工作区在：" + path
	}

	// The window's title bar is hidden, so the pane keeps clear of the
	// traffic lights in its corner, and the empty room of it moves the
	// window, as the top bar does.
	bar := ui.Current().TitleBar()
	ui.Column().Style(s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Gap(14), s.Padding(48),
		s.Justify(s.Center), s.Align(s.Start),
	), s.Dynamic(func() s.Attr {
		b := bar.Get()
		left, top := float32(48), float32(48)
		if b.Left+12 > left {
			left = b.Left + 12
		}
		if b.Bottom+16 > top {
			top = b.Bottom + 16
		}
		return s.Of(s.PaddingLeft(left), s.PaddingTop(top))
	})).DragWindow().Label("欢迎页").Children(func() {
		ui.Image(logo).Fit(ui.Contain).Style(s.Of(s.Width(48), s.Height(48)))
		ui.Text("MoWen 莫问").Style(s.Of(s.FontSize(22), s.FontWeight(s.Semibold), s.TextColor(colText)))
		ui.Text("调得通，才算写完。").Style(styMuted)

		ui.Text("还没有工作区。").Style(s.Of(s.FontSize(14), s.TextColor(colText)))
		ui.Text("工作区就是一个装请求和集合的普通文件夹：放在你自己的电脑上，可以整个丢进 git，也可以随时删掉。这里的东西不上传到任何地方。").
			Style(s.Of(s.FontSize(13), s.TextColor(colTextMuted), s.Wrap(true), s.Width(560)))

		// The path, written by hand, or picked from the disk.
		ui.Row().Style(s.Of(s.Gap(8))).Children(func() {
			ui.TextInput(st.WelcomeName).Style(s.Of(s.Width(400))).Placeholder("mowen 或 /Users/你/工作区").Label("工作区位置")
			ui.Button("浏览…").OnClick(func() { st.ChooseWorkspaceFolder() })
		})
		ui.Text(where).Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
		ui.Text("只写名字就放在你的主目录下；写全路径就放那里。选好了文件夹，它就是工作区的根目录。").Style(styMuted)

		ui.Row().Style(s.Of(s.Gap(8))).Children(func() {
			ui.PrimaryButton("创建工作区").OnClick(func() { st.CreateWorkspace(false) })
			ui.Button("打开已有工作区…").OnClick(func() { st.OpenExistingWorkspace() })
			ui.Button("创建带示例的工作区").OnClick(func() { st.CreateWorkspace(true) })
		})

		ui.Text("示例工作区里放了一个「示例」集合和几个请求，先看看再删也行。").Style(styMuted)

		// When there is a workspace already, the way back is here.
		ui.Show(func() bool { return st.Workspace.Peek() != "" }, func() {
			ui.Button("返回主界面").OnClick(func() { st.Panel.Set("") })
		})
	})
}
