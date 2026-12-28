package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// TestTheResponseBodyCanBePickedAndCopied checks that the answer of a
// request can be picked with the pointer and copied, the way a text in
// any other program is: the user drags over it, or takes it all with
// Cmd+A, and puts it on the clipboard with Cmd+C.
func TestTheResponseBodyCanBePickedAndCopied(t *testing.T) {
	st := newTestState(t)
	st.Response.Set(model.Response{Status: 200, Body: "hello world"})
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	box, ok := tt.Find("hello world")
	if !ok {
		t.Fatal("窗口里没有响应的正文")
	}
	// A press on the text gives it the focus, and then Cmd+A takes all
	// of it and Cmd+C puts it on the clipboard.
	tt.ClickAt(ui.Point{X: box.X + 2, Y: box.Center().Y})
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "hello world" {
		t.Fatalf("复制到的是 %q，不是 %q", got, "hello world")
	}
}

// TestTheJSONAnswerCanBePickedAndCopied checks the same for an answer
// that is laid out and colored: it is copied as it is shown.
func TestTheJSONAnswerCanBePickedAndCopied(t *testing.T) {
	st := newTestState(t)
	st.Response.Set(model.Response{Status: 200, Body: `{"ok":true}`})
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	pretty := "{\n  \"ok\": true\n}"
	box, ok := tt.Find(pretty)
	if !ok {
		t.Fatalf("窗口里的 JSON 没有被摊开：%q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: box.X + 2, Y: box.Center().Y})
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != pretty {
		t.Fatalf("复制到的是 %q，不是 %q", got, pretty)
	}
}

// TestTheCopyButtonCopiesWhatIsShown checks that the copy button puts
// the answer on the clipboard, as it is shown in the window: the body as
// it came back, or the body laid out when it is JSON.
func TestTheCopyButtonCopiesWhatIsShown(t *testing.T) {
	st := newTestState(t)
	st.Response.Set(model.Response{Status: 200, Body: `{"ok":true}`})
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	if err := tt.Click("复制"); err != nil {
		t.Fatalf("点不到复制的按钮：%v", err)
	}
	tt.Frame()
	want := "{\n  \"ok\": true\n}"
	if got := tt.Clipboard(); got != want {
		t.Fatalf("复制到的是 %q，不是 %q", got, want)
	}

	// With the beautify off, the raw body is what is shown, and so what
	// is copied.
	if err := tt.Click("美化"); err != nil {
		t.Fatalf("点不到美化的按钮：%v", err)
	}
	tt.Frame()
	if err := tt.Click("复制"); err != nil {
		t.Fatalf("点不到复制的按钮：%v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != `{"ok":true}` {
		t.Fatalf("复制到的是 %q，不是 %q", got, `{"ok":true}`)
	}
}
