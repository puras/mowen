package ui

import (
	"context"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mowen/internal/assert"
	"mowen/internal/model"
)

// requestBuilder is the pane where a request is written: its method, its
// URL, its parameters, its headers, its body and its assertions.
func requestBuilder(st *State) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
			// The row holds the request itself: the method, the address,
			// and the two buttons that act on it.
			ui.Select(st.DraftMethod, []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}).
				Style(s.Of(s.Width(150))).OnChange(func() { st.Dirty.Set(true) })
			ui.TextInput(st.DraftURL).Style(styInput).Placeholder("https://api.example.com/path").
				Label("请求地址").
				OnChange(func() { st.Dirty.Set(true); st.RefreshMissing() })
			// Save and send sit right by the address, where the
			// request is written, not up in the corner.
			ui.Button("保存").OnClick(func() { st.Save() })
			ui.PrimaryButton(func() string {
				if st.Sending.Get() {
					return "发送中…"
				}
				return "发送"
			}).Disabled(func() bool { return st.Sending.Get() }).
				OnClick(func() { st.Send(context.Background()) })
		})
		// The variables the request uses and that nothing defines
		// are told before the request is sent: the user does not
		// have to wait for the request to fail to know.
		ui.Show(func() bool { return len(st.Missing.Get()) > 0 }, func() {
			ui.Text(func() string { return missingText(st) }).
				Style(s.Of(s.FontSize(12), s.TextColor(colDanger)))
		})
		// The tables can grow past the room, so they scroll.
		ui.ScrollView().Style(styScroll).Children(func() {
			tabs(st)
		})
	})
}

// tabs are the parts of a request: the parameters, the headers, the body and
// the assertions. The headers suggest the common names; the parameters do
// not.
func tabs(st *State) {
	tab := st.Tab
	ui.Tabs(tab, "参数", "请求头", "请求体", "断言")
	ui.TabPanels(tab,
		func() { keyValueTable(st, "参数", st.Params, st.SetParams, false) },
		func() { keyValueTable(st, "请求头", st.Headers, st.SetHeaders, true) },
		func() { bodyEditor(st) },
		func() { assertionTable(st) },
	)
}

// row is one editable line of a table. The ID keeps the line the same as
// the table changes, so the text the user typed stays in its field.
type row struct {
	ID      int
	Key     string
	Value   string
	Enabled bool
}

// Equal says that two lines are the same line when they have the same
// ID: the text in them changes while the user types, and the line is
// not rebuilt under the user's hands.
func (r row) Equal(b row) bool { return r.ID == b.ID }

// blankRows is how many empty lines a key-value table shows at the end
// below what the request holds, ready to be typed in: adding a line is
// then not a separate step the user has to take first.
const blankRows = 2

// displayRows returns the lines of a key-value table as the window shows
// them: the ones the request holds and enough empty lines below them to
// type into. The empty lines have IDs of their own and are not part of
// the request until something is typed in them.
func displayRows(st *State, rows []row) []row {
	out := append([]row(nil), rows...)
	blanks := 0
	for i := len(out) - 1; i >= 0; i-- {
		if out[i].Key == "" && out[i].Value == "" {
			blanks++
			continue
		}
		break
	}
	for ; blanks < blankRows; blanks++ {
		out = append(out, row{ID: st.nextID(), Enabled: true})
	}
	return out
}

// hasRow tells whether the table holds the line with an ID.
func hasRow(rows []row, id int) bool {
	for _, r := range rows {
		if r.ID == id {
			return true
		}
	}
	return false
}

// keyValueTable is a table of the rows of a key and a value. The empty
// lines at the end are there to be typed in; a small plus below them adds
// another line for a longer table. suggest offers the common header names
// in the name field.
func keyValueTable(st *State, title string, rows *ui.Signal[[]row], put func([]row), suggest bool) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Text(title).Style(styLabel)
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
			ui.For(func() []row { return displayRows(st, rows.Get()) }, func(r row) int { return r.ID }, func(r row) {
				keyValueRow(st, r, rows, put, suggest)
			})
		})
		ui.Row().Style(styRow).Children(func() {
			ui.Button("+").Style(s.Of(s.Width(32))).Label("加一行").OnClick(func() {
				put(append(append([]row(nil), rows.Peek()...), row{ID: st.nextID(), Enabled: true}))
			})
		})
	})
}

// keyValueRow is one line of the table of keys and values.
func keyValueRow(st *State, r row, rows *ui.Signal[[]row], put func([]row), suggest bool) {
	// The text the user types goes into its own signal, and the table is
	// written back when it changes. A line that is not in the table yet
	// is an empty line shown at the end: the first thing typed in it puts
	// it into the table, with the same ID, so the caret stays where it is.
	edit := func(set func(*row)) {
		cur := rows.Peek()
		if !hasRow(cur, r.ID) {
			cur = append(append([]row(nil), cur...), row{
				ID:      r.ID,
				Key:     st.CellSignal(r.ID, "key").Peek(),
				Value:   st.CellSignal(r.ID, "value").Peek(),
				Enabled: st.EnabledSignal(r.ID).Peek(),
			})
		}
		put(changeRow(cur, r.ID, set))
		st.RefreshMissing()
	}
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
		ui.Checkbox(st.EnabledSignal(r.ID), "").OnChange(func() {
			edit(func(x *row) { x.Enabled = st.EnabledSignal(r.ID).Peek() })
		})
		if suggest {
			headerKeyInput(st.CellSignal(r.ID, "key"), func() {
				name := st.CellSignal(r.ID, "key").Peek()
				// A name picked from the list fills its usual value in
				// when the value is still empty.
				if v := headerDefaultValue(name); v != "" && st.CellSignal(r.ID, "value").Peek() == "" {
					st.CellSignal(r.ID, "value").Set(v)
					edit(func(x *row) { x.Key = name; x.Value = v })
					return
				}
				edit(func(x *row) { x.Key = name })
			})
		} else {
			ui.TextInput(st.CellSignal(r.ID, "key")).Style(s.Of(s.Width(160))).Placeholder("名称").
				OnChange(func() { edit(func(x *row) { x.Key = st.CellSignal(r.ID, "key").Peek() }) })
		}
		ui.TextInput(st.CellSignal(r.ID, "value")).Style(styInput).Placeholder("值").
			OnChange(func() { edit(func(x *row) { x.Value = st.CellSignal(r.ID, "value").Peek() }) })
		ui.Button("删除").OnClick(func() {
			out := dropRow(rows.Peek(), r.ID)
			if len(out) != len(rows.Peek()) {
				put(out)
			}
		})
	})
}

// changeRow returns the rows with one row changed.
func changeRow(rows []row, id int, set func(*row)) []row {
	out := append([]row(nil), rows...)
	for i := range out {
		if out[i].ID == id {
			set(&out[i])
			break
		}
	}
	return out
}

// dropRow returns the rows without one row.
func dropRow(rows []row, id int) []row {
	out := make([]row, 0, len(rows))
	for _, r := range rows {
		if r.ID != id {
			out = append(out, r)
		}
	}
	return out
}

// bodyEditor is the pane where the body of a request is written.
func bodyEditor(st *State) {
	kind := st.BodyType
	types := []string{model.BodyNone, model.BodyJSON, model.BodyForm, model.BodyURLEncoded, model.BodyRaw, model.BodyGraphQL}
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Row().Style(styRow).Children(func() {
			ui.Text("类型").Style(styLabel)
			ui.Select(kind, types).Style(s.Of(s.Width(180))).OnChange(func() { st.Dirty.Set(true) })
			// 格式化只在 JSON 时有意义：别的格式摊不开，所以那时不
			// 给这个按钮，免得用户按了没有反应。
			ui.Show(func() bool { return st.BodyType.Get() == model.BodyJSON }, func() {
				ui.Button("格式化").OnClick(func() { st.FormatBody() })
			})
		})
		ui.TextArea(st.DraftBody).Style(s.Of(s.Width(s.Fill), s.Height(180), s.Font("monospace"), s.FontSize(12))).
			Placeholder("请求体").OnChange(func() { st.Dirty.Set(true); st.RefreshMissing() })
	})
}

// assertionTable is the pane where the assertions of a request are.
func assertionTable(st *State) {
	rows := st.Assertions
	kinds := []string{
		model.AssertStatus, model.AssertTime, model.AssertJSONPath,
		model.AssertContains, model.AssertRegex, model.AssertHeader, model.AssertScript,
	}
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Row().Style(styRow).Children(func() {
			ui.Text("断言").Style(styLabel)
			ui.Spacer()
			ui.Button("添加一条").OnClick(func() {
				st.SetAssertions(append(append([]arow(nil), rows.Peek()...),
					arow{ID: st.nextID(), Type: model.AssertStatus, Operator: assert.OpEQ, Enabled: true}))
			})
		})
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
			ui.For(rows, func(a arow) int { return a.ID }, func(a arow) {
				assertionRow(st, a, rows, kinds)
			})
		})
	})
}

// arow is one editable assertion.
type arow struct {
	ID       int
	Type     string
	Operator string
	Path     string
	Value    string
	Enabled  bool
}

// Equal says that two lines are the same line when they have the same
// ID and the same kind: the text in them changes while the user types,
// and the line is not rebuilt under the user's hands. A line of another
// kind is built again, as its operators are of that kind.
func (a arow) Equal(b arow) bool { return a.ID == b.ID && a.Type == b.Type }

// assertionRow is one line of the table of assertions.
func assertionRow(st *State, a arow, rows *ui.Signal[[]arow], kinds []string) {
	edit := func(set func(*arow)) {
		out := append([]arow(nil), rows.Peek()...)
		for i := range out {
			if out[i].ID == a.ID {
				set(&out[i])
				break
			}
		}
		st.SetAssertions(out)
	}
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
		ui.SelectNamed(st.ACellSignal(a.ID, "type"), kinds, assertionTypeName).Style(s.Of(s.Width(130))).
			OnChange(func() {
				kind := st.ACellSignal(a.ID, "type").Peek()
				op := st.ACellSignal(a.ID, "operator").Peek()
				ops := operatorsFor(kind)
				if !containsString(ops, op) {
					op = ops[0]
					st.ACellSignal(a.ID, "operator").Set(op)
				}
				edit(func(x *arow) { x.Type = kind; x.Operator = op })
			})
		ui.SelectNamed(st.ACellSignal(a.ID, "operator"), operatorsFor(a.Type), operatorName).Style(s.Of(s.Width(130))).
			OnChange(func() { edit(func(x *arow) { x.Operator = st.ACellSignal(a.ID, "operator").Peek() }) })
		ui.TextInput(st.ACellSignal(a.ID, "path")).Style(s.Of(s.Width(160))).Placeholder("路径").
			OnChange(func() { edit(func(x *arow) { x.Path = st.ACellSignal(a.ID, "path").Peek() }) })
		ui.TextInput(st.ACellSignal(a.ID, "value")).Style(styInput).Placeholder("期望值").
			OnChange(func() { edit(func(x *arow) { x.Value = st.ACellSignal(a.ID, "value").Peek() }) })
		ui.Button("删除").OnClick(func() {
			out := make([]arow, 0, len(rows.Peek()))
			for _, r := range rows.Peek() {
				if r.ID != a.ID {
					out = append(out, r)
				}
			}
			st.SetAssertions(out)
		})
	})
}

// containsString tells whether a list holds a value.
func containsString(list []string, value string) bool {
	for _, s := range list {
		if s == value {
			return true
		}
	}
	return false
}

// assertionTypeName is the name of a kind of assertion in the window.
func assertionTypeName(kind string) string {
	switch kind {
	case model.AssertStatus:
		return "状态码"
	case model.AssertTime:
		return "响应时间"
	case model.AssertJSONPath:
		return "JSON 路径"
	case model.AssertContains:
		return "响应体包含"
	case model.AssertRegex:
		return "响应体正则"
	case model.AssertHeader:
		return "响应头"
	case model.AssertScript:
		return "脚本"
	}
	return kind
}

// operatorName is the name of an operator of an assertion in the window.
func operatorName(op string) string {
	switch op {
	case assert.OpEQ:
		return "等于"
	case assert.OpNEQ:
		return "不等于"
	case assert.OpContains:
		return "包含"
	case assert.OpNotContains:
		return "不包含"
	case assert.OpMatches:
		return "匹配"
	case assert.OpGT:
		return "大于"
	case assert.OpGTE:
		return "不小于"
	case assert.OpLT:
		return "小于"
	case assert.OpLTE:
		return "不大于"
	case assert.OpExists:
		return "存在"
	case assert.OpNotExists:
		return "不存在"
	}
	return op
}

// operatorsFor gives the operators a kind of assertion can use. They are
// the ones internal/assert knows how to run: an operator it does not know
// makes the assertion fail.
func operatorsFor(kind string) []string {
	switch kind {
	case model.AssertStatus:
		return []string{assert.OpEQ, assert.OpNEQ, assert.OpGT, assert.OpGTE, assert.OpLT, assert.OpLTE}
	case model.AssertTime:
		return []string{assert.OpLT, assert.OpLTE, assert.OpGT, assert.OpGTE}
	case model.AssertJSONPath:
		return []string{
			assert.OpExists, assert.OpNotExists, assert.OpEQ, assert.OpNEQ,
			assert.OpContains, assert.OpNotContains, assert.OpMatches,
			assert.OpGT, assert.OpGTE, assert.OpLT, assert.OpLTE,
		}
	case model.AssertContains:
		return []string{assert.OpContains, assert.OpNotContains, assert.OpEQ, assert.OpNEQ}
	case model.AssertRegex:
		return []string{assert.OpMatches}
	case model.AssertHeader:
		return []string{assert.OpEQ, assert.OpNEQ, assert.OpContains, assert.OpNotContains, assert.OpMatches}
	default:
		return []string{assert.OpEQ}
	}
}

// itoa is a small helper for the numbers the app shows.
func itoa(n int) string { return strconv.Itoa(n) }

// atoi reads a number the user typed, and gives 0 when it is not one.
func atoi(text string) int {
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return 0
	}
	return n
}
