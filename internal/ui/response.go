package ui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// responsePane is the pane that shows what came back: the status, the time,
// the headers, the body and the result of the assertions.
func responsePane(st *State) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10))).Children(func() {
		ui.Row().Style(styRow).Children(func() {
			ui.Text("响应").Style(styLabel)
			ui.Spacer()
			ui.Show(func() bool { return st.Sending.Get() }, func() {
				ui.Text("发送中…").Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
			})
			beautifyButton(st)
			ui.Button("复制").OnClick(func() {
				ui.Current().Clipboard().SetText(responseText(st))
				st.Toast.Set("已复制")
			})
		})
		responseSummary(st)
		assertionResults(st)
		responseBody(st)
	})
}

// responseSummary is the line of the status, the time and the size.
func responseSummary(st *State) {
	res := st.Response
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(12))).Children(func() {
		ui.Text(func() string {
			r := res.Get()
			return fmt.Sprintf("%d %s", r.Status, r.StatusText)
		}).Style(s.Dynamic(func() s.Attr {
			return s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(statusColor(res.Get().Status)))
		}))
		ui.Text(func() string {
			r := res.Get()
			return fmt.Sprintf("%d ms", r.DurationMS)
		}).Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
		ui.Text(func() string {
			r := res.Get()
			return fmt.Sprintf("%d B", r.Size)
		}).Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
	})
}

// statusColor gives the status code its own color.
func statusColor(status int) s.Color {
	switch {
	case status >= 200 && status < 300:
		return colAccent
	case status >= 300 && status < 400:
		return s.Hex("#F5A524")
	case status >= 400:
		return colDanger
	default:
		return colTextMuted
	}
}

// assertionResults is the list of the assertions and how they went.
func assertionResults(st *State) {
	results := st.Asserts
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
		ui.For(results, func(r model.AssertionResult) string { return r.Name + r.Type }, func(r model.AssertionResult) {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				ui.Text(resultMark(r.Passed)).Style(s.Of(s.TextColor(passedColor(r.Passed)), s.Width(16)))
				ui.Text(r.Name).Style(s.Of(s.FontSize(12), s.TextColor(colText)))
				ui.Text(r.Detail).Style(s.Of(s.FontSize(11), s.TextColor(colTextMuted)))
			})
		})
	})
}

// resultMark is the mark in front of the result of an assertion.
func resultMark(passed bool) string {
	if passed {
		return "✓"
	}
	return "✕"
}

// passedColor gives the result of an assertion its own color.
func passedColor(passed bool) s.Color {
	if passed {
		return colAccent
	}
	return colDanger
}

// beautifyButton is the button that turns the pretty JSON on and off.
// It is on to begin with: a JSON answer is hard to read as it comes.
func beautifyButton(st *State) {
	ui.Button("美化").Style(s.Dynamic(func() s.Attr {
		if st.Beautify.Get() {
			return s.Of(
				s.Background(colAccentSoft), s.TextColor(colAccent),
				s.BorderColor(colAccent),
			)
		}
		return s.Of(s.TextColor(colTextMuted))
	})).OnClick(func() {
		st.Beautify.Set(!st.Beautify.Get())
	})
}

// responseBody is the body of the response, in the way the user asked
// for: laid out and colored when it is JSON and the beautify is on,
// and as it came back otherwise.
func responseBody(st *State) {
	res := st.Response
	ui.ScrollView().Style(styScroll).Children(func() {
		ui.Show(func() bool { return st.Beautify.Get() && isJSON(res.Get().Body) }, func() {
			ui.Spans(func() []ui.Span {
				text, ok := prettyJSON(res.Get().Body)
				if !ok {
					return nil
				}
				return jsonSpans(text)
			}).Style(styJSON).Selectable()
		})
		ui.Show(func() bool { return !st.Beautify.Get() || !isJSON(res.Get().Body) }, func() {
			ui.Text(func() string {
				r := res.Get()
				if r.Error != "" {
					return r.Error
				}
				return r.Body
			}).Style(s.Dynamic(func() s.Attr {
				body := res.Get().Body
				if strings.Contains(body, "\n") {
					return styMonoBlock
				}
				return styMono
			})).Selectable()
		})
	})
}

// responseText is the response as the user sees it: the body as it came
// back, or the body laid out when it is JSON and the beautify is on. It
// is what the copy button puts on the clipboard.
func responseText(st *State) string {
	r := st.Response.Peek()
	if r.Error != "" {
		return r.Error
	}
	if st.Beautify.Get() {
		if text, ok := prettyJSON(r.Body); ok {
			return text
		}
	}
	return r.Body
}

// isJSON says whether a body is a JSON text, and so can be laid out
// and colored.
func isJSON(body string) bool {
	_, ok := prettyJSON(body)
	return ok
}
