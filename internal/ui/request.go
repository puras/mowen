package ui

import (
	"context"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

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
// the assertions.
func tabs(st *State) {
	tab := st.Tab
	ui.Tabs(tab, "参数", "请求头", "请求体", "断言")
	ui.TabPanels(tab,
		func() { keyValueTable(st, "参数", st.Params, st.SetParams) },
		func() { keyValueTable(st, "请求头", st.Headers, st.SetHeaders) },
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

// keyValueTable is a table of the rows of a key and a value, with a button
// to add one.
func keyValueTable(st *State, title string, rows *ui.Signal[[]row], put func([]row)) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Row().Style(styRow).Children(func() {
			ui.Text(title).Style(styLabel)
			ui.Spacer()
			ui.Button("添加一行").OnClick(func() {
				put(append(append([]row(nil), rows.Peek()...), row{ID: st.nextID(), Enabled: true}))
			})
		})
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
			ui.For(rows, func(r row) int { return r.ID }, func(r row) {
				keyValueRow(st, r, rows, put)
			})
		})
	})
}

// keyValueRow is one line of the table of keys and values.
func keyValueRow(st *State, r row, rows *ui.Signal[[]row], put func([]row)) {
	// The text the user types goes into its own signal, and the table is
	// written back when it changes.
	edit := func(set func(*row)) {
		put(changeRow(rows.Peek(), r.ID, set))
		st.RefreshMissing()
	}
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
		ui.Checkbox(st.EnabledSignal(r.ID), "").OnChange(func() {
			edit(func(x *row) { x.Enabled = !x.Enabled })
		})
		ui.TextInput(st.CellSignal(r.ID, "key")).Style(s.Of(s.Width(160))).Placeholder("名称").
			OnChange(func() { edit(func(x *row) { x.Key = st.CellSignal(r.ID, "key").Peek() }) })
		ui.TextInput(st.CellSignal(r.ID, "value")).Style(styInput).Placeholder("值").
			OnChange(func() { edit(func(x *row) { x.Value = st.CellSignal(r.ID, "value").Peek() }) })
		ui.Button("删除").OnClick(func() {
			put(dropRow(rows.Peek(), r.ID))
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
		})
		ui.TextArea(st.DraftBody).Style(s.Of(s.Width(s.Fill), s.Height(180), s.Font("monospace"), s.FontSize(12))).
			Placeholder("请求体").OnChange(func() { st.Dirty.Set(true); st.RefreshMissing() })
	})
}

// assertionTable is the pane where the assertions of a request are.
func assertionTable(st *State) {
	rows := st.Assertions
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Row().Style(styRow).Children(func() {
			ui.Text("断言").Style(styLabel)
			ui.Spacer()
			ui.Button("添加一条").OnClick(func() {
				st.SetAssertions(append(append([]arow(nil), rows.Peek()...),
					arow{ID: st.nextID(), Type: model.AssertStatus, Operator: "equals", Enabled: true}))
			})
		})
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
			ui.For(rows, func(a arow) int { return a.ID }, func(a arow) {
				assertionRow(st, a, rows)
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
func assertionRow(st *State, a arow, rows *ui.Signal[[]arow]) {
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
		ui.Select(st.ACellSignal(a.ID, "type"), []string{
			model.AssertStatus, model.AssertTime, model.AssertJSONPath,
			model.AssertContains, model.AssertRegex, model.AssertHeader, model.AssertScript,
		}).Style(s.Of(s.Width(130))).OnChange(func() { edit(func(x *arow) { x.Type = st.ACellSignal(a.ID, "type").Peek() }) })
		ui.Select(st.ACellSignal(a.ID, "operator"), operatorsFor(a.Type)).Style(s.Of(s.Width(130))).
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

// operatorsFor gives the operators a kind of assertion can use.
func operatorsFor(kind string) []string {
	switch kind {
	case model.AssertStatus:
		return []string{"equals", "notEquals", "greaterThan", "lessThan", "inRange"}
	case model.AssertTime:
		return []string{"lessThan", "greaterThan"}
	case model.AssertJSONPath:
		return []string{"equals", "notEquals", "contains", "exists", "notExists", "typeIs", "matches"}
	case model.AssertContains:
		return []string{"contains", "notContains", "equals"}
	case model.AssertRegex:
		return []string{"matches", "notMatches"}
	case model.AssertHeader:
		return []string{"equals", "notEquals", "contains", "exists"}
	default:
		return []string{"equals"}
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
