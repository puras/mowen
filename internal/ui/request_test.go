package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// TestTheEmptyLinesAreNotMadeUpAgain checks that the empty lines a table
// holds are only there at the start: a line that is used is not made up
// again, so the table keeps the size the user left it at.
func TestTheEmptyLinesAreNotMadeUpAgain(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()
	if got := len(st.Params.Peek()); got != blankRows {
		t.Fatalf("参数表里有 %d 行，应该是 %d 行", got, blankRows)
	}
	if err := tt.Focus("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Type("page")
	tt.Frame()
	rows := st.Params.Peek()
	if len(rows) != blankRows {
		t.Fatalf("填了一行之后表里有 %d 行，应该是 %d 行：%v", len(rows), blankRows, rows)
	}
	if rows[0].Key != "page" {
		t.Errorf("第一行的名称是 %q，应该是 page", rows[0].Key)
	}
	if rows[1].Key != "" || rows[1].Value != "" {
		t.Errorf("第二行不是空的：%v", rows[1])
	}
}

// TestALineOfTheTableCanBeDeleted checks that the user can take a line
// away: a line that was typed in and an empty line alike. The line
// stays away: the text that was in it does not bring it back.
func TestALineOfTheTableCanBeDeleted(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()
	if err := tt.Focus("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Type("page")
	tt.Frame()
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	rows := st.Params.Peek()
	if len(rows) != blankRows-1 {
		t.Fatalf("删掉一行之后表里有 %d 行，应该是 %d 行：%v", len(rows), blankRows-1, rows)
	}
	for _, r := range rows {
		if r.Key == "page" {
			t.Errorf("删掉的行又回来了：%v", rows)
		}
	}
	if got := st.Collect().Params; len(got) != 0 {
		t.Errorf("请求里还有参数：%v", got)
	}
}

// TestAnEmptyLineOfTheTableCanBeDeleted checks that an empty line of a
// table can be taken away too: it is a line of the table like any other.
func TestAnEmptyLineOfTheTableCanBeDeleted(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(View(st), 1320, 840)
	tt.Frame()
	before := len(st.Params.Peek())
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := len(st.Params.Peek()); got != before-1 {
		t.Fatalf("删掉空行之后表里有 %d 行，应该是 %d 行", got, before-1)
	}
}

// TestTheContentTypeFollowsTheBody checks the Content-Type a request is
// sent with: it says what the body of the request is, so it follows the
// kind of the body, and it is not there when the body has none.
func TestTheContentTypeFollowsTheBody(t *testing.T) {
	cases := []struct {
		kind string
		want string
	}{
		{model.BodyNone, ""},
		{model.BodyJSON, "application/json"},
		{model.BodyGraphQL, "application/json"},
		{model.BodyURLEncoded, "application/x-www-form-urlencoded"},
		{model.BodyRaw, "text/plain"},
		{model.BodyBinary, "application/octet-stream"},
	}
	for _, c := range cases {
		if got := contentTypeFor(c.kind); got != c.want {
			t.Errorf("%s 的 Content-Type 是 %q，应该是 %q", c.kind, got, c.want)
		}
	}
	// A form body carries the boundary it is written with, so it is
	// not given a Content-Type of its own here.
	if got := contentTypeFor(model.BodyForm); got != "" {
		t.Errorf("表单的 Content-Type 是 %q，应该是空的", got)
	}
}
