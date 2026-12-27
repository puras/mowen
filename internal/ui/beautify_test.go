package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// TestPrettyJSONLaysTheAnswerOut checks that a JSON answer is laid out
// over many lines, and that a text that is not JSON is left alone.
func TestPrettyJSONLaysTheAnswerOut(t *testing.T) {
	text, ok := prettyJSON(`{"ok":true,"items":[1,2]}`)
	if !ok {
		t.Fatal("JSON 没有被摊开")
	}
	want := "{\n  \"ok\": true,\n  \"items\": [\n    1,\n    2\n  ]\n}"
	if text != want {
		t.Fatalf("摊开得不对：\n%s", text)
	}
	if _, ok := prettyJSON("不是 JSON"); ok {
		t.Fatal("不是 JSON 的东西也被摊开了")
	}
}

// TestJSONSpansCutTheText checks that the pieces of a JSON text are cut
// out of it: the keys, the strings, the numbers and the words.
func TestJSONSpansCutTheText(t *testing.T) {
	text, ok := prettyJSON(`{"ok":true,"n":1,"s":"x"}`)
	if !ok {
		t.Fatal("JSON 没有被摊开")
	}
	var keys, strings, numbers, literals int
	for _, sp := range jsonSpans(text) {
		switch sp.Text {
		case `"ok"`:
			keys++
		case `"x"`:
			strings++
		case "1":
			numbers++
		case "true":
			literals++
		}
	}
	if keys != 1 || strings != 1 || numbers != 1 || literals != 1 {
		t.Fatalf("切得不对：键 %d，字符串 %d，数字 %d，字面量 %d", keys, strings, numbers, literals)
	}
}

// TestTheJSONAnswerIsLaidOut checks that the answer of a request is
// shown laid out, and that the beautify button turns that off.
func TestTheJSONAnswerIsLaidOut(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	st.Response.Set(model.Response{Status: 200, Body: `{"ok":true,"items":[1,2]}`})
	tt.Frame()

	if st.Beautify.Peek() != true {
		t.Fatal("美化一开始不是开着的")
	}
	// The answer is laid out over many lines.
	pretty := "{\n  \"ok\": true,\n  \"items\": [\n    1,\n    2\n  ]\n}"
	box, ok := tt.Find(pretty)
	if !ok {
		t.Fatal("窗口里的 JSON 没有被摊开")
	}
	if box.H < 60 {
		t.Fatalf("摊开的 JSON 只有一行高：%v", box)
	}

	// The button is there, and it turns the beautify off.
	button, ok := tt.Find("美化")
	if !ok {
		t.Fatal("窗口里没有美化的按钮")
	}
	copyBox, ok := tt.Find("复制")
	if !ok {
		t.Fatal("窗口里没有复制的按钮")
	}
	if button.Center().Y != copyBox.Center().Y || button.Center().X > copyBox.Center().X {
		t.Fatalf("美化的按钮不在复制按钮的左边：美化 %v，复制 %v", button.Center(), copyBox.Center())
	}
	if err := tt.Click("美化"); err != nil {
		t.Fatalf("点不到美化的按钮：%v", err)
	}
	tt.Frame()
	if st.Beautify.Peek() {
		t.Fatal("点了按钮，美化还开着")
	}
	if _, ok := tt.Find(`{"ok":true,"items":[1,2]}`); !ok {
		t.Fatal("关了美化，窗口里的还是摊开的 JSON")
	}
}
