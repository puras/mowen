package ui

import (
	"strings"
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

// TestFormatJSONLaysTheBodyOut checks that the JSON of a body is laid
// out over many lines, and that the variables in it stay as they were.
func TestFormatJSONLaysTheBodyOut(t *testing.T) {
	text, ok := formatJSON(`{"name":"莫问","n":1}`)
	if !ok {
		t.Fatal("JSON 没有被摊开")
	}
	want := "{\n  \"name\": \"莫问\",\n  \"n\": 1\n}"
	if text != want {
		t.Fatalf("摊开得不对：\n%s", text)
	}
	// A variable that stands where a value stands comes back as it was.
	text, ok = formatJSON(`{"id":{{id}},"name":"{{name}}"}`)
	if !ok {
		t.Fatal("带变量的 JSON 没有被摊开")
	}
	if !strings.Contains(text, "{{id}}") || !strings.Contains(text, "{{name}}") {
		t.Fatalf("变量没有留下来：\n%s", text)
	}
	if _, ok := formatJSON("不是 JSON"); ok {
		t.Fatal("不是 JSON 的东西也被摊开了")
	}
}

// TestTheRequestBodyCanBeLaidOut checks that the button of the body
// lays the body out, and only when the body is JSON.
func TestTheRequestBodyCanBeLaidOut(t *testing.T) {
	st := newTestState(t)
	st.BodyType.Set(model.BodyJSON)
	st.Tab.Set(2)
	st.DraftBody.Set(`{"name":"莫问","n":1}`)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	if _, ok := tt.Find("格式化"); !ok {
		t.Fatal("请求体里没有格式化的按钮")
	}
	if err := tt.Click("格式化"); err != nil {
		t.Fatalf("点不到格式化的按钮：%v", err)
	}
	tt.Frame()
	want := "{\n  \"name\": \"莫问\",\n  \"n\": 1\n}"
	if st.DraftBody.Peek() != want {
		t.Fatalf("请求体没有摊开：\n%s", st.DraftBody.Peek())
	}

	// A body of another kind cannot be laid out, so the button is not
	// there at all.
	st.BodyType.Set(model.BodyForm)
	tt.Frame()
	if _, ok := tt.Find("格式化"); ok {
		t.Fatal("不是 JSON 的请求体也有格式化的按钮")
	}
	st.BodyType.Set(model.BodyJSON)
	tt.Frame()

	// A body that is not JSON is left alone, and the user is told.
	st.DraftBody.Set("不是 JSON")
	tt.Frame()
	if err := tt.Click("格式化"); err != nil {
		t.Fatalf("点不到格式化的按钮：%v", err)
	}
	tt.Frame()
	if st.DraftBody.Peek() != "不是 JSON" {
		t.Fatalf("不是 JSON 的请求体被改了：%q", st.DraftBody.Peek())
	}
	if !strings.Contains(st.Toast.Peek(), "还不是 JSON") {
		t.Fatalf("没有告诉用户摊不开：%q", st.Toast.Peek())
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
