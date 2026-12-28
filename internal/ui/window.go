package ui

import (
	"context"
	_ "embed"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// logoPNG is the icon of the app: a lens and a mint dot, the mark of
// MoWen.
//
//go:embed icon.png
var logoPNG []byte

// logo is the mark of the app, decoded once and kept on the GPU.
var logo, _ = ui.DecodeBitmap(logoPNG)

// View is the window's view: it runs once, as the window opens, and the
// elements it makes last as long as the window. What changes afterwards is
// bound to the signals of the state.
func View(st *State) func() {
	return func() {
		c := ui.Current()
		st.setContext(c)
		c.SetTheme(theme())

		// Running the whole collection is not ready yet, so there is
		// no button and no shortcut for it.
		ui.Shortcut(ui.Cmd, ui.KeyS, func() { st.Save() })
		ui.Shortcut(ui.Cmd, ui.KeyN, func() { st.AskNew(st.Collection.Peek(), "", "request") })
		ui.Shortcut(ui.Cmd, ui.KeyComma, func() { st.Panel.Set("settings") })
		ui.Shortcut(ui.Cmd, ui.KeyEnter, func() { st.Send(context.Background()) })
		ui.Shortcut(ui.Cmd, ui.KeyK, func() { st.Palette.Open.Set(true) })

		command.Palette(st.Palette, st.Commands(), st.RunCommand)

		// The width of the sidebar is the user's: they drag the
		// divider to change it, and it is kept for the next session.
		// It is written when the drag is over, so a drag does not
		// write the file on every step of it.
		var saveWidth *time.Timer
		ui.Watch(st.SidebarWidth.Get, func(width, prev float32) {
			if width == prev {
				return
			}
			if saveWidth != nil {
				saveWidth.Stop()
			}
			saveWidth = time.AfterFunc(400*time.Millisecond, func() {
				st.App.SetSidebarWidth(width)
			})
		})

		newNameBox(st)
		confirmBox(st)

		ui.Column().Style(styApp).Children(func() {
			ui.Show(func() bool { return st.Panel.Get() != "welcome" }, func() {
				toolbar(st)
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
				ui.Show(func() bool { return st.Panel.Get() == "welcome" }, func() {
					welcomePane(st)
				})
				ui.Show(func() bool { return st.Panel.Get() != "welcome" }, func() {
					// The sidebar and the panels share the room,
					// and the divider between them is the user's
					// to drag.
					ui.Split(st.SidebarWidth, func() {
						sidebar(st)
					}, func() {
						ui.Column().Style(styPanel).Children(func() {
							ui.Show(func() bool { return st.Panel.Get() == "" }, func() {
								workspace(st)
							})
							ui.Show(func() bool { return st.Panel.Get() == "settings" }, func() {
								settingsPane(st)
							})
							ui.Show(func() bool { return st.Panel.Get() == "runner" }, func() {
								runnerPane(st)
							})
							ui.Show(func() bool { return st.Panel.Get() == "ai" }, func() {
								aiPane(st)
							})
							ui.Show(func() bool { return st.Panel.Get() == "import" }, func() {
								importPane(st)
							})
							ui.Show(func() bool { return st.Panel.Get() == "env" }, func() {
								envPane(st)
							})
						})
					}).Limits(ui.SplitLimits{FirstMin: 200, FirstMax: 460}).
						Reset(240).Handle(8).Label("侧栏分割线").
						Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
				})
			})
			toast(st)
		})
	}
}

// toast is the line at the bottom of the window. It is always there: it
// says where the request is, and what just happened. The line itself
// does not come and go, so a message never shifts the rest of the
// window.
func toast(st *State) {
	msg := st.Toast
	ui.Row().Style(styStatus).Children(func() {
		ui.Text(func() string { return statusWhere(st) }).
			Style(s.Of(s.TextColor(colTextMuted), s.MaxWidth(520), s.SingleLine(true), s.Ellipsis("…"))).
			Label("状态栏位置")
		// The changes that are not saved yet say so.
		ui.Show(func() bool { return st.Dirty.Get() }, func() {
			ui.Text("  ·  未保存").Style(s.Of(s.TextColor(colAccent)))
		})
		ui.Spacer()
		ui.Text(msg).Style(s.Of(s.TextColor(colText)))
	})
	// The message goes away after a while, so it does not stay in the way.
	ui.Watch(msg.Get, func(text, prev string) {
		if text == "" || text == prev {
			return
		}
		ui.Current().After(3*time.Second, func() {
			if msg.Peek() == text {
				msg.Set("")
			}
		})
	})
}

// statusWhere says where the request being edited is: the collection it
// is in and its path in it.
//
// It reads the signals with Get, so the text follows them: open another
// request and the place in the bar follows it. Peek would read the value
// without subscribing, and the text would stay at whatever it was when
// the window opened.
func statusWhere(st *State) string {
	path := st.Path.Get()
	if path == "" {
		if col := st.Collection.Get(); col != "" {
			return "集合 " + col
		}
		return ""
	}
	col := st.RequestCollection.Get()
	if col == "" {
		return path
	}
	return col + "/" + path
}

// newNameBox asks what the new request, folder or collection is called.
// It is the one place a new thing is made, so the user never has to hunt
// for a panel to do it. The same box renames a thing.
func newNameBox(st *State) {
	ui.Dialog(st.NameOpen, func(panel ui.Element) {
		ui.Column().Style(s.Of(s.Width(320), s.Gap(10))).Children(func() {
			ui.Text(st.NameTitle).Style(styTitle)
			name := ui.TextInput(st.NameText)
			name.Label("名称")
			name.Focus()
			name.OnSubmit(func() { st.MakeNew() })
			ui.Row().Style(s.Of(s.Gap(8), s.Justify(s.End))).Children(func() {
				ui.Button("取消").OnClick(func() { st.NameOpen.Set(false) })
				ui.PrimaryButton("确定").OnClick(func() { st.MakeNew() })
			})
		})
	})
}

// confirmBox asks the user to be sure before a thing that cannot be
// undone is done.
func confirmBox(st *State) {
	ui.Dialog(st.ConfirmOpen, func(panel ui.Element) {
		ui.Column().Style(s.Of(s.Width(320), s.Gap(12))).Children(func() {
			ui.Text(st.ConfirmText).Style(s.Of(s.FontSize(13), s.TextColor(colText), s.Wrap(true)))
			ui.Row().Style(s.Of(s.Gap(8), s.Justify(s.End))).Children(func() {
				ui.Button("取消").OnClick(func() { st.ConfirmOpen.Set(false) })
				ui.PrimaryButton("确定").Style(s.Of(s.Background(colDanger), s.TextColor(colBackground))).
					OnClick(func() { st.Confirm() })
			})
		})
	})
}

// toolbar is the bar at the top of the window: the brand on the left,
// the environment and the tools of the workspace on the right.
//
// The title bar of the window is hidden, so the traffic lights of macOS
// sit over this bar, as they do in MoCo: the bar leaves them the room
// they take, and the empty parts of it move the window.
func toolbar(st *State) {
	bar := ui.Current().TitleBar()
	ui.Row().Style(styToolbar, s.Dynamic(func() s.Attr {
		b := bar.Get()
		// The room the window's controls take: the traffic lights on
		// the left (macOS), the window buttons on the right (Windows).
		// A gap of its own keeps what the bar holds off them.
		left, right := b.Left, b.Right
		if left > 0 {
			left += 12
		} else {
			left = 10
		}
		if right > 0 {
			right += 8
		} else {
			right = 10
		}
		// The bar is as tall as the traffic lights need, at least, so
		// that what it holds sits in their middle.
		h := float32(36)
		if b.Bottom > 0 {
			h = b.Bottom + 12
		}
		return s.Of(s.PaddingLeft(left), s.PaddingRight(right), s.MinHeight(h))
	})).DragWindow().Label("顶栏").Children(func() {
		ui.Image(logo).Fit(ui.Contain).Style(s.Of(s.Width(20), s.Height(20), s.NoShrink(true)))
		// The name of the app takes the user back to the request being
		// built, as MoCo's does to its project.
		ui.Button("MoWen 莫问").Style(styBrand).OnClick(func() { st.Panel.Set("") })
		ui.Text("调得通，才算写完。").Style(styMuted)
		ui.Spacer()
		// The environment belongs to the whole workspace, not to a
		// collection, so it sits here and not in the sidebar. The
		// drop-down says which environment is in use, and the user
		// picks another one there; the button opens the place where
		// the environments and their variables are kept.
		ui.SelectNamed(st.Env, func() []string { return envOptions(st) }, envName).
			Style(styField).OnChange(func() { st.UseEnv(st.Env.Peek()) })
		ui.Button("环境").Style(styWidget).OnClick(func() { st.Panel.Set("env") })
		// Running the whole collection is not ready yet, so the button
		// stays greyed out and does nothing.
		ui.Button("跑集合").Style(styWidget).Disabled(true)
		ui.Button("AI").Style(styWidget).OnClick(func() { st.Panel.Set("ai") })
		ui.Button("导入导出").Style(styWidget).OnClick(func() { st.Panel.Set("import") })
		ui.Button("设置").Style(styWidget).OnClick(func() { st.Panel.Set("settings") })
	})
}

// workspace is the request builder above and the response below, with a
// divider between them the user can drag.
func workspace(st *State) {
	ui.SplitVerticalPercent(st.SplitPercent, func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10), s.Padding(12))).Children(func() {
			requestBuilder(st)
		})
	}, func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10), s.Padding(12))).Children(func() {
			responsePane(st)
		})
	}).Reset(55).Handle(8).Label("响应分割线").Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
}
