// Package assert evaluates the assertions of a request against its response.
package assert

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/dop251/goja"

	"mowen/internal/model"
)

// Operators of the declarative assertions.
const (
	OpEQ          = "eq"
	OpNEQ         = "neq"
	OpContains    = "contains"
	OpNotContains = "not_contains"
	OpMatches     = "matches"
	OpGT          = "gt"
	OpGTE         = "gte"
	OpLT          = "lt"
	OpLTE         = "lte"
	OpExists      = "exists"
	OpNotExists   = "not_exists"
)

// Evaluate runs every enabled assertion of a request.
func Evaluate(req model.Request, resp model.Response) []model.AssertionResult {
	var out []model.AssertionResult
	for _, a := range req.Assertions {
		if !a.Enabled {
			continue
		}
		out = append(out, evaluateOne(a, resp))
	}
	return out
}

func evaluateOne(a model.Assertion, resp model.Response) model.AssertionResult {
	name := a.Name
	if name == "" {
		name = defaultName(a)
	}
	res := model.AssertionResult{Name: name, Type: a.Type}
	switch a.Type {
	case model.AssertStatus:
		res.Expected = a.Value
		res.Actual = strconv.Itoa(resp.Status)
		code, err := strconv.Atoi(strings.TrimSpace(a.Value))
		if err != nil {
			res.Detail = "期望的状态码不是数字"
			return res
		}
		res.Passed = compareNumber(float64(resp.Status), float64(code), a.Operator)
		res.Detail = describe(a.Operator, "状态码 "+res.Actual, a.Value)
	case model.AssertTime:
		res.Expected = a.Value
		res.Actual = strconv.FormatInt(resp.DurationMS, 10)
		limit, err := strconv.ParseFloat(strings.TrimSpace(a.Value), 64)
		if err != nil {
			res.Detail = "期望的时间不是数字"
			return res
		}
		res.Passed = compareNumber(float64(resp.DurationMS), limit, a.Operator)
		res.Detail = describe(a.Operator, res.Actual+" ms", a.Value+" ms")
	case model.AssertHeader:
		value := ""
		found := false
		for k, v := range resp.Headers {
			if strings.EqualFold(k, a.Path) {
				value = strings.Join(v, ", ")
				found = true
				break
			}
		}
		res.Expected = a.Value
		res.Actual = value
		if !found {
			res.Detail = "响应头 " + a.Path + " 不存在"
			return res
		}
		res.Passed = compareString(value, a.Value, a.Operator)
		res.Detail = describe(a.Operator, a.Path+": "+value, a.Value)
	case model.AssertContains:
		res.Expected = a.Value
		res.Actual = resp.Body
		// 选“响应体包含”而没写算子时，就是包含，不是相等。
		op := a.Operator
		if op == "" {
			op = OpContains
		}
		res.Passed = compareString(resp.Body, a.Value, op)
		res.Detail = describe(op, "响应体", a.Value)
	case model.AssertRegex:
		res.Expected = a.Value
		re, err := regexp.Compile(a.Value)
		if err != nil {
			res.Detail = "正则表达式写错了：" + err.Error()
			return res
		}
		res.Passed = re.MatchString(resp.Body)
		res.Detail = describe(OpMatches, "响应体", a.Value)
	case model.AssertJSONPath:
		value, ok := lookupJSON(resp.Body, a.Path)
		res.Expected = a.Value
		res.Actual = fmt.Sprintf("%v", value)
		if !ok {
			res.Detail = "响应里没有路径 " + a.Path
			return res
		}
		if a.Operator == OpExists || a.Operator == "" {
			res.Passed = true
			res.Detail = "路径 " + a.Path + " 存在"
			return res
		}
		if a.Operator == OpNotExists {
			res.Passed = false
			res.Detail = "路径 " + a.Path + " 存在"
			return res
		}
		actual := fmt.Sprintf("%v", value)
		if num, err := strconv.ParseFloat(actual, 64); err == nil {
			expected, err := strconv.ParseFloat(a.Value, 64)
			if err == nil {
				res.Passed = compareNumber(num, expected, a.Operator)
				res.Detail = describe(a.Operator, actual, a.Value)
				return res
			}
		}
		res.Passed = compareString(actual, a.Value, a.Operator)
		res.Detail = describe(a.Operator, actual, a.Value)
	case model.AssertScript:
		ok, detail := runScript(a.Script, resp)
		res.Passed = ok
		res.Detail = detail
	default:
		res.Detail = "未知的断言类型 " + a.Type
	}
	return res
}

func defaultName(a model.Assertion) string {
	switch a.Type {
	case model.AssertStatus:
		return "状态码是 " + a.Value
	case model.AssertTime:
		return "响应时间 " + a.Operator + " " + a.Value + " 毫秒"
	case model.AssertHeader:
		return "响应头 " + a.Path
	case model.AssertJSONPath:
		return "JSON " + a.Path + " " + a.Operator + " " + a.Value
	case model.AssertContains:
		return "响应体包含 " + a.Value
	case model.AssertRegex:
		return "响应体匹配 " + a.Value
	case model.AssertScript:
		return "脚本"
	}
	return a.Type
}

func describe(op, actual, expected string) string {
	switch op {
	case OpEQ:
		return actual + " 等于 " + expected
	case OpNEQ:
		return actual + " 不等于 " + expected
	case OpContains:
		return actual + " 包含 " + expected
	case OpNotContains:
		return actual + " 不包含 " + expected
	case OpMatches:
		return actual + " 匹配 " + expected
	case OpGT:
		return actual + " 大于 " + expected
	case OpGTE:
		return actual + " 不小于 " + expected
	case OpLT:
		return actual + " 小于 " + expected
	case OpLTE:
		return actual + " 不大于 " + expected
	case OpExists:
		return actual + " 存在"
	case OpNotExists:
		return actual + " 不存在"
	}
	return actual + " vs " + expected
}

func compareNumber(actual, expected float64, op string) bool {
	switch op {
	case OpEQ, "":
		return actual == expected
	case OpNEQ:
		return actual != expected
	case OpGT:
		return actual > expected
	case OpGTE:
		return actual >= expected
	case OpLT:
		return actual < expected
	case OpLTE:
		return actual <= expected
	}
	return false
}

func compareString(actual, expected, op string) bool {
	switch op {
	case OpEQ, "":
		return actual == expected
	case OpNEQ:
		return actual != expected
	case OpContains:
		return strings.Contains(actual, expected)
	case OpNotContains:
		return !strings.Contains(actual, expected)
	case OpMatches:
		re, err := regexp.Compile(expected)
		return err == nil && re.MatchString(actual)
	case OpGT, OpGTE, OpLT, OpLTE:
		a, err1 := strconv.ParseFloat(actual, 64)
		b, err2 := strconv.ParseFloat(expected, 64)
		if err1 != nil || err2 != nil {
			return false
		}
		return compareNumber(a, b, op)
	case OpExists:
		return true
	case OpNotExists:
		return false
	}
	return false
}

// lookupJSON reads a value out of a JSON document. The path is a small
// JSONPath: $.a.b[0].c, a.b.c, with * for any child.
func lookupJSON(body, path string) (any, bool) {
	var doc any
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		return nil, false
	}
	path = strings.TrimSpace(path)
	path = strings.TrimPrefix(path, "$")
	path = strings.TrimPrefix(path, ".")
	if path == "" {
		return doc, true
	}
	current := []any{doc}
	for _, seg := range splitPath(path) {
		var next []any
		for _, cur := range current {
			switch seg {
			case "*":
				switch c := cur.(type) {
				case map[string]any:
					for _, v := range c {
						next = append(next, v)
					}
				case []any:
					next = append(next, c...)
				}
			default:
				switch c := cur.(type) {
				case map[string]any:
					if v, ok := c[seg]; ok {
						next = append(next, v)
					}
				case []any:
					if i, err := strconv.Atoi(seg); err == nil && i >= 0 && i < len(c) {
						next = append(next, c[i])
					}
				}
			}
		}
		if len(next) == 0 {
			return nil, false
		}
		current = next
	}
	if len(current) == 0 {
		return nil, false
	}
	if len(current) == 1 {
		return current[0], true
	}
	return current, true
}

// splitPath breaks a path into its parts: a.b.c, a.b[0].c, $["a"]["b"].
func splitPath(path string) []string {
	var out []string
	for _, part := range strings.Split(path, ".") {
		part = strings.TrimSpace(part)
		for part != "" {
			// a name before the brackets: items[0]
			if idx := strings.Index(part, "["); idx >= 0 {
				if name := part[:idx]; name != "" {
					out = append(out, name)
				}
				part = part[idx:]
			}
			if !strings.HasPrefix(part, "[") {
				out = append(out, part)
				break
			}
			end := strings.Index(part, "]")
			if end < 0 {
				break
			}
			out = append(out, strings.Trim(part[1:end], "'\""))
			part = part[end+1:]
		}
	}
	return out
}

// runScript runs a JavaScript check in a sandbox that has no host powers.
func runScript(script string, resp model.Response) (bool, string) {
	vm := goja.New()
	vm.Set("status", resp.Status)
	vm.Set("body", resp.Body)
	vm.Set("durationMs", resp.DurationMS)
	vm.Set("headers", resp.Headers)
	var parsed any
	if err := json.Unmarshal([]byte(resp.Body), &parsed); err == nil {
		vm.Set("json", parsed)
	} else {
		vm.Set("json", nil)
	}
	// The script is written as a function body, so a `return` at the top
	// level is what the user expects.
	value, err := vm.RunString("(function(){" + script + "\n})()")
	if err != nil {
		return false, "脚本执行失败：" + err.Error()
	}
	if value == nil {
		return false, "脚本没有返回任何东西"
	}
	if obj, ok := value.Export().(bool); ok {
		if obj {
			return true, "脚本返回了 true"
		}
		return false, "脚本返回了 false"
	}
	return false, "脚本只能返回 true 或 false"
}
