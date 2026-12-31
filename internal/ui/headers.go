package ui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// commonHeaders are the header names a request often needs, offered as
// suggestions in the name field of the headers table: a familiar one is
// picked from the list rather than typed.
var commonHeaders = []string{
	"Accept",
	"Accept-Encoding",
	"Accept-Language",
	"Authorization",
	"Cache-Control",
	"Content-Type",
	"Cookie",
	"Origin",
	"Referer",
	"User-Agent",
	"X-API-Key",
	"X-Requested-With",
}

// headerDefaultValue is the value a header usually takes: a suggestion
// whose name is picked in an empty name gets it filled in, to change or
// leave as it is.
func headerDefaultValue(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "accept", "content-type":
		return "application/json"
	case "accept-encoding":
		return "gzip, deflate"
	case "cache-control":
		return "no-cache"
	}
	return ""
}

// matchHeaders gives the common headers the text filters to: all of them
// while nothing is typed, the ones that hold what is typed otherwise.
func matchHeaders(filter string) []string {
	f := strings.ToLower(strings.TrimSpace(filter))
	if f == "" {
		return commonHeaders
	}
	out := make([]string, 0, len(commonHeaders))
	for _, h := range commonHeaders {
		if strings.Contains(strings.ToLower(h), f) {
			out = append(out, h)
		}
	}
	return out
}

// headerKeyInput is the field of the name of a header: a text box that
// suggests the common headers as the user types or clicks it, so a
// familiar header is picked from a list. Any other name is still typed
// as before. onChange runs after the user changes the text, by typing or
// by picking an option.
func headerKeyInput(sig *ui.Signal[string], onChange func()) *ui.TextInputElement {
	cb := ui.ComboboxBase(sig)
	cb.Input.Style(s.Of(s.Width(160))).Placeholder("名称").Label("名称")
	cb.Input.OnChange(onChange)
	cb.Popup(func(panel ui.Element) {
		panel.Style(styMenu)
		ui.For(func() []string { return matchHeaders(cb.Filter()) }, func(h string) string { return h }, func(h string) {
			cb.Item(h).Style(styMenuItem).Children(func() {
				ui.Text(h).Style(s.Of(s.FontSize(12), s.TextColor(colText)))
			})
		})
		cb.Empty(func() {
			ui.Text("没有这个常用头，照写就行").Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
		})
	})
	return cb.Input
}
