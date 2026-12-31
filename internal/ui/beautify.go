package ui

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The kinds of the pieces of a JSON text. They each have their own
// color, so that the shape of the answer can be read at a glance.
const (
	jsonPlain = iota
	jsonKey
	jsonString
	jsonNumber
	jsonLiteral
	jsonPunct
)

// prettyJSON lays a JSON text out over many lines, so that it can be
// read. It says false when the text is not JSON at all: then the user
// gets what came back, as it came back.
func prettyJSON(body string) (string, bool) {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return "", false
	}
	if !json.Valid([]byte(trimmed)) {
		return "", false
	}
	var out bytes.Buffer
	if err := json.Indent(&out, []byte(trimmed), "", "  "); err != nil {
		return "", false
	}
	return out.String(), true
}

// jsonSpans cuts a JSON text into the pieces that are colored: the
// keys, the strings, the numbers, the true/false/null and the signs.
func jsonSpans(text string) []ui.Span {
	var spans []ui.Span
	add := func(text string, kind int) {
		if text == "" {
			return
		}
		spans = append(spans, ui.Span{Text: text, Style: jsonStyle(kind)})
	}
	i, n := 0, len(text)
	for i < n {
		c := text[i]
		switch {
		case c == '"':
			end := stringEnd(text, i)
			add(text[i:end], jsonKeyKind(text, end))
			i = end
		case c == '-' || (c >= '0' && c <= '9'):
			end := i
			for end < n && strings.ContainsRune("+-0123456789.eE", rune(text[end])) {
				end++
			}
			add(text[i:end], jsonNumber)
			i = end
		case strings.HasPrefix(text[i:], "true"), strings.HasPrefix(text[i:], "false"), strings.HasPrefix(text[i:], "null"):
			end := i
			for end < n && (text[end] >= 'a' && text[end] <= 'z') {
				end++
			}
			add(text[i:end], jsonLiteral)
			i = end
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			end := i
			for end < n && (text[end] == ' ' || text[end] == '\t' || text[end] == '\n' || text[end] == '\r') {
				end++
			}
			add(text[i:end], jsonPlain)
			i = end
		default:
			add(text[i:i+1], jsonPunct)
			i++
		}
	}
	return spans
}

// stringEnd finds where the string that starts at i ends: the quote
// that closes it, and what is past it.
func stringEnd(text string, i int) int {
	j := i + 1
	for j < len(text) {
		if text[j] == '\\' {
			j += 2
			continue
		}
		if text[j] == '"' {
			return j + 1
		}
		j++
	}
	return len(text)
}

// jsonKeyKind says whether a string is the name of a field: what
// follows it is a colon.
func jsonKeyKind(text string, end int) int {
	j := end
	for j < len(text) && (text[j] == ' ' || text[j] == '\t') {
		j++
	}
	if j < len(text) && text[j] == ':' {
		return jsonKey
	}
	return jsonString
}

// jsonStyle gives a piece of JSON its own color.
func jsonStyle(kind int) s.Attr {
	switch kind {
	case jsonKey:
		return s.Of(s.TextColor(colJSONKey))
	case jsonString:
		return s.Of(s.TextColor(colJSONString))
	case jsonNumber:
		return s.Of(s.TextColor(colJSONNumber))
	case jsonLiteral:
		return s.Of(s.TextColor(colJSONLiteral))
	case jsonPunct:
		return s.Of(s.TextColor(colJSONPunct))
	default:
		return s.Attr{}
	}
}

// varUse finds the variables a text uses, as {{name}}.
var varUse = regexp.MustCompile(`\{\{[^{}]+\}\}`)

// formatJSON lays a JSON text out over many lines, the way the answer
// of a request is laid out. The text of a request often holds variables
// like {{token}}, and those are not JSON: they are put aside as marks
// while the text is laid out, and put back after, so that what the user
// typed stays what they typed.
func formatJSON(text string) (string, bool) {
	uses := varUse.FindAllStringIndex(text, -1)
	if len(uses) == 0 {
		out, ok := prettyJSON(text)
		return out, ok
	}
	// Two kinds of marks: one for a variable that stands inside a string,
	// and one for a variable that stands where a value stands. A bare mark
	// is not JSON where a value stands, so that one is put aside with
	// quotes around it, and the quotes are taken off after.
	inMarks := make([]string, len(uses))
	outMarks := make([]string, len(uses))
	for i := range uses {
		inMarks[i] = "__mowen_in_" + strconv.Itoa(i) + "__"
		outMarks[i] = "__mowen_out_" + strconv.Itoa(i) + "__"
	}
	var masked strings.Builder
	last := 0
	for i, m := range uses {
		mark := inMarks[i]
		if !inString(text, m[0]) {
			mark = `"` + outMarks[i] + `"`
		}
		masked.WriteString(text[last:m[0]])
		masked.WriteString(mark)
		last = m[1]
	}
	masked.WriteString(text[last:])
	out, ok := prettyJSON(masked.String())
	if !ok {
		return "", false
	}
	// The marks go back to the variables they stood for.
	for i, m := range uses {
		use := text[m[0]:m[1]]
		out = strings.Replace(out, `"`+outMarks[i]+`"`, use, 1)
		out = strings.Replace(out, inMarks[i], use, 1)
	}
	return out, true
}

// inString says whether the place in the text is inside a string: a
// quote that is not escaped opens one, and the next quote closes it.
func inString(text string, at int) bool {
	inside := false
	for i := 0; i < at && i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '"':
			inside = !inside
		}
	}
	return inside
}
