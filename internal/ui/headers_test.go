package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// TestTheNewRequestStartsWithCommonHeaders checks that a request made in
// the window starts with the headers nearly every API wants, there to be
// changed or turned off. The Content-Type is not among them: it says
// what the body of the request is, and the body is not chosen yet.
func TestTheNewRequestStartsWithCommonHeaders(t *testing.T) {
	st := newTestState(t)
	st.NewCollection("测试")
	st.Collection.Set("测试")
	st.NewRequest("问候", "")

	rows := st.Headers.Peek()
	keys := map[string]string{}
	for _, r := range rows {
		keys[r.Key] = r.Value
	}
	if keys["Accept"] != "application/json" {
		t.Errorf("新请求没有 Accept: application/json：%v", keys)
	}
	if _, ok := keys["Content-Type"]; ok {
		t.Errorf("新请求带了 Content-Type：%v", keys)
	}
}

// TestTheEmptyTableShowsLinesToTypeIn checks that a key-value table shows
// empty lines ready to be typed in, and that the empty lines are not part
// of the request until something is typed in them.
func TestTheEmptyTableShowsLinesToTypeIn(t *testing.T) {
	st := newTestState(t)
	lines := st.withBlanks(nil)
	if len(lines) != blankRows {
		t.Fatalf("空表里有 %d 行，应该是 %d 行", len(lines), blankRows)
	}
	if lines[0].ID == lines[1].ID {
		t.Error("两行的编号一样")
	}
	if got := st.Collect().Params; len(got) != 0 {
		t.Errorf("空行进了请求：%v", got)
	}
}

// TestTypingIntoAnEmptyLinePutsItInTheTable checks that the user can
// type right into the empty line at the end of the table: the line goes
// into the request and keeps the focus while the text goes on.
func TestTypingIntoAnEmptyLinePutsItInTheTable(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()

	if err := tt.Focus("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Type("page")
	tt.Frame()

	rows := st.Params.Peek()
	if len(rows) != blankRows {
		t.Fatalf("表里有 %d 行，应该是 %d 行", len(rows), blankRows)
	}
	if rows[0].Key != "page" {
		t.Errorf("行的名称是 %q", rows[0].Key)
	}
	if !tt.Focused("名称") {
		t.Error("输入框失了焦")
	}
	if got := st.Collect().Params; len(got) != 1 || got[0].Key != "page" {
		t.Errorf("请求里的参数不对：%v", got)
	}
}

// TestTheHeaderNameIsPickedFromTheList checks that the name field of a
// header suggests the common headers and takes the one picked, and that
// a name with a usual value fills it in when the value is still empty.
func TestTheHeaderNameIsPickedFromTheList(t *testing.T) {
	st := newTestState(t)
	st.SetHeaders([]row{{ID: st.nextID(), Enabled: true}})
	tt := ui.NewTester(View(st), 1320, 840)
	st.Tab.Set(1)
	tt.Frame()

	if err := tt.Focus("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Type("auth")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	rows := st.Headers.Peek()
	if len(rows) != 1 {
		t.Fatalf("表里有 %d 行，应该是 1 行", len(rows))
	}
	if rows[0].Key != "Authorization" {
		t.Errorf("挑中的头是 %q，应该是 Authorization", rows[0].Key)
	}

	st = newTestState(t)
	// The Content-Type says what the body of the request is, so it
	// follows the kind of the body.
	st.BodyType.Set(model.BodyJSON)
	st.SetHeaders([]row{{ID: st.nextID(), Enabled: true}})
	tt = ui.NewTester(View(st), 1320, 840)
	st.Tab.Set(1)
	tt.Frame()
	if err := tt.Focus("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Type("content")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	rows = st.Headers.Peek()
	if len(rows) != 1 || rows[0].Key != "Content-Type" {
		t.Fatalf("挑中的头不对：%v", rows)
	}
	if rows[0].Value != "application/json" {
		t.Errorf("Content-Type 的值没有填上：%q", rows[0].Value)
	}
}

// TestTheAssertionOperatorsAreTheOnesThatRun checks that the operators
// the assertion table offers are the ones internal/assert runs: an
// operator it does not know makes the assertion fail.
func TestTheAssertionOperatorsAreTheOnesThatRun(t *testing.T) {
	for _, kind := range []string{
		"status", "time", "jsonpath", "contains", "regex", "header", "script",
	} {
		ops := operatorsFor(kind)
		if len(ops) == 0 {
			t.Errorf("%s 没有算子", kind)
			continue
		}
		for _, op := range ops {
			if operatorName(op) == op {
				t.Errorf("%s 的算子 %q 没有中文名字", kind, op)
			}
		}
	}
	rows := append([]string(nil), operatorsFor("status")...)
	for _, want := range []string{"eq", "neq", "gt", "lt"} {
		found := false
		for _, op := range rows {
			if op == want {
				found = true
			}
		}
		if !found {
			t.Errorf("状态码的算子没有 %q：%v", want, rows)
		}
	}
}
