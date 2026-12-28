package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// busyTitleBar is the room the traffic lights of macOS take in a window
// with a hidden title bar: 72 wide on the left, 28 down from the top.
var busyTitleBar = ui.TitleBar{Height: 28, Left: 72, Bottom: 28}

// TestTheTopBarLeavesRoomForTheTrafficLights checks that the bar at the
// top of the window is the title bar the app draws itself: it is as high
// as the traffic lights need, and what it holds starts to the right of
// them.
func TestTheTopBarLeavesRoomForTheTrafficLights(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.SetTitleBar(busyTitleBar)

	bar, ok := tt.Find("顶栏")
	if !ok {
		t.Fatalf("窗口里没有顶栏：%q", tt.Texts())
	}
	if bar.Y != 0 {
		t.Errorf("顶栏不在窗口顶上：%v", bar)
	}
	if bar.H < busyTitleBar.Bottom+12 {
		t.Errorf("顶栏只有 %.0f 高，交通灯要占到 %.0f 下面：%v", bar.H, busyTitleBar.Bottom, bar)
	}
	brand, ok := tt.Find("MoWen 莫问")
	if !ok {
		t.Fatalf("顶栏里没有标题：%q", tt.Texts())
	}
	if brand.X < busyTitleBar.Left+12 {
		t.Errorf("标题压在交通灯下面：标题从 %.0f 开始，交通灯占到 %.0f", brand.X, busyTitleBar.Left)
	}
	if brand.Y < 0 || brand.Y+brand.H > bar.Y+bar.H {
		t.Errorf("标题不在顶栏里：标题 %v，顶栏 %v", brand, bar)
	}
}

// TestTheTopBarMovesTheWindow checks that the empty room of the top bar
// moves the window, a double click on it goes to the window, and the
// buttons on the bar still take their clicks.
func TestTheTopBarMovesTheWindow(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.SetTitleBar(busyTitleBar)

	bar, ok := tt.Find("顶栏")
	if !ok {
		t.Fatalf("窗口里没有顶栏：%q", tt.Texts())
	}
	slogan, ok := tt.Find("调得通，才算写完。")
	if !ok {
		t.Fatalf("顶栏里没有口号：%q", tt.Texts())
	}
	env, ok := tt.Find("环境 · 未选择")
	if !ok {
		t.Fatalf("顶栏里没有环境：%q", tt.Texts())
	}
	// A point in the empty room between the brand and the environment.
	p := ui.Point{X: (slogan.X + slogan.W + env.X) / 2, Y: bar.Y + bar.H/2}
	if slogan.X+slogan.W >= env.X {
		t.Fatalf("口号和环境之间没有空位：口号 %v，环境 %v", slogan, env)
	}
	if !tt.DragRegionAt(p) {
		t.Errorf("顶栏的空白处 %.0f,%.0f 拖不动窗口", p.X, p.Y)
	}
	tt.ClickAt(p)
	if tt.WindowDrags() != 1 {
		t.Errorf("在顶栏空白处按一下，窗口移动了 %d 次", tt.WindowDrags())
	}
	tt.PressButton(p, 0, 2)
	tt.ReleaseButton(p, 0)
	if tt.TitleBarDoubleClicks() != 1 {
		t.Errorf("双击顶栏空白处，窗口收到 %d 次", tt.TitleBarDoubleClicks())
	}

	// A button on the bar takes its click, and does not move the window.
	drags := tt.WindowDrags()
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("顶栏里的设置按钮点不到：%v", err)
	}
	if st.Panel.Peek() != "settings" {
		t.Errorf("点了设置，面板却是 %q", st.Panel.Peek())
	}
	if tt.WindowDrags() != drags {
		t.Errorf("点顶栏里的按钮时窗口动了")
	}
}

// TestTheWelcomePaneMovesTheWindow checks that the welcome pane, shown
// without the top bar, keeps clear of the traffic lights too and moves
// the window where it is empty.
func TestTheWelcomePaneMovesTheWindow(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	st.Panel.Set("welcome")
	tt.SetTitleBar(busyTitleBar)

	title, ok := tt.Find("MoWen 莫问")
	if !ok {
		t.Fatalf("欢迎页里没有标题：%q", tt.Texts())
	}
	if title.X < busyTitleBar.Left+12 {
		t.Errorf("欢迎页的标题压在交通灯下面：%v", title)
	}
	p := ui.Point{X: 640, Y: 700}
	if !tt.DragRegionAt(p) {
		t.Errorf("欢迎页的空白处 %.0f,%.0f 拖不动窗口", p.X, p.Y)
	}
	tt.ClickAt(p)
	if tt.WindowDrags() != 1 {
		t.Errorf("在欢迎页空白处按一下，窗口移动了 %d 次", tt.WindowDrags())
	}
}
