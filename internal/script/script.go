// Package script runs the pre- and post-scripts of a request in a sandbox
// that has no host powers. A script can read the request and the response
// and set runtime variables with setVar.
package script

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dop251/goja"

	"mowen/internal/model"
	"mowen/internal/vars"
)

// Run runs a script. When resp is nil the script runs before the request.
func Run(code string, req model.Request, resp *model.Response, scope vars.Scope, setVar func(name, value string)) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil
	}
	vm := goja.New()
	vm.Set("request", map[string]any{
		"method":  req.Method,
		"url":     req.URL,
		"headers": req.Headers,
		"body":    req.Body,
		"name":    req.Name,
	})
	vm.Set("vars", scope.Flatten())
	vm.Set("setVar", func(name string, value string) {
		if scope.Runtime == nil {
			return
		}
		scope.Runtime[name] = value
		if setVar != nil {
			setVar(name, value)
		}
	})
	if resp != nil {
		vm.Set("response", map[string]any{
			"status":  resp.Status,
			"headers": resp.Headers,
			"body":    resp.Body,
			"time":    resp.Time,
		})
		vm.Set("status", resp.Status)
		vm.Set("body", resp.Body)
		vm.Set("headers", resp.Headers)
		var parsed any
		if err := json.Unmarshal([]byte(resp.Body), &parsed); err == nil {
			vm.Set("json", parsed)
		} else {
			vm.Set("json", nil)
		}
	}
	// The script is written as a function body, so a `return` at the top
	// level is what the user expects.
	if _, err := vm.RunString("(function(){" + code + "\n})()"); err != nil {
		return fmt.Errorf("%w", err)
	}
	return nil
}
