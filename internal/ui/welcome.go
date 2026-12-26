package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// welcomePane is what the app shows when there is no workspace yet. It
// asks the user to make one, instead of making a default behind their
// back: the workspace is the user's own folder, and they should say
// where it is.
func welcomePane(st *State) {
	ui.Column().Style(s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Gap(14), s.Padding(48),
		s.Justify(s.Center), s.Align(s.Start),
	)).Children(func() {
		ui.Image(logo).Fit(ui.Contain).Style(s.Of(s.Width(48), s.Height(48)))
		ui.Text("MoWen 莫问").Style(s.Of(s.FontSize(22), s.FontWeight(s.Semibold), s.TextColor(colText)))
		ui.Text("调得通，才算写完。").Style(styMuted)

		ui.Text("还没有工作区。").Style(s.Of(s.FontSize(14), s.TextColor(colText)))
		ui.Text("工作区就是一个装请求和集合的普通文件夹：放在你自己的电脑上，可以整个丢进 git，也可以随时删掉。这里的东西不上传到任何地方。").
			Style(s.Of(s.FontSize(13), s.TextColor(colTextMuted), s.Wrap(true), s.Width(560)))

		ui.TextInput(st.WelcomeName).Style(s.Of(s.Width(320))).Placeholder("mowen").Label("工作区名字")
		ui.Text("放在你的主目录下；写全路径也行，比如 /Users/你/工作区").Style(styMuted)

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
