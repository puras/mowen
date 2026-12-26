// Package vars resolves {{variable}} placeholders and redacts secrets.
package vars

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Scope holds the variables of one source, from the lowest to the highest
// priority: global, collection, environment, runtime.
type Scope struct {
	Global     map[string]string
	Collection map[string]string
	Environment map[string]string
	Runtime    map[string]string
}

// Lookup returns the value of a variable and whether it was found.
func (s Scope) Lookup(name string) (string, bool) {
	if v, ok := s.Runtime[name]; ok {
		return v, true
	}
	if v, ok := s.Environment[name]; ok {
		return v, true
	}
	if v, ok := s.Collection[name]; ok {
		return v, true
	}
	if v, ok := s.Global[name]; ok {
		return v, true
	}
	return "", false
}

// Flatten merges every scope into one map, runtime wins.
func (s Scope) Flatten() map[string]string {
	out := map[string]string{}
	for _, m := range []map[string]string{s.Global, s.Collection, s.Environment, s.Runtime} {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

var pattern = regexp.MustCompile(`\{\{\s*([^}]+?)\s*\}\}`)

// Builtin returns the value of a built-in variable such as $timestamp.
func Builtin(name string) (string, bool) {
	switch name {
	case "$timestamp":
		return strconv.FormatInt(time.Now().Unix(), 10), true
	case "$timestampMs":
		return strconv.FormatInt(time.Now().UnixMilli(), 10), true
	case "$iso8601":
		return time.Now().UTC().Format(time.RFC3339), true
	case "$uuid":
		return uuid(), true
	case "$randomInt":
		n, err := rand.Int(rand.Reader, big.NewInt(1000000))
		if err != nil {
			return "0", true
		}
		return n.String(), true
	case "$randomString":
		return randomString(12), true
	case "$randomEmail":
		return fmt.Sprintf("user%d@example.com", randomInt(100000)), true
	case "$randomPhone":
		return fmt.Sprintf("1%d%09d", randomInt(10), randomInt(1000000000)), true
	}
	return "", false
}

// Resolve replaces every {{name}} in text with its value. Unknown variables
// are left untouched and reported in missing.
func (s Scope) Resolve(text string) (string, []string) {
	var missing []string
	out := pattern.ReplaceAllStringFunc(text, func(m string) string {
		name := strings.TrimSpace(m[2 : len(m)-2])
		if v, ok := Builtin(name); ok {
			return v
		}
		if v, ok := s.Lookup(name); ok {
			return v
		}
		missing = append(missing, name)
		return m
	})
	return out, missing
}

// Undefined lists the variables a text uses but no scope defines.
func (s Scope) Undefined(text string) []string {
	_, missing := s.Resolve(text)
	return missing
}

// Names lists every variable name a text uses.
func Names(text string) []string {
	var out []string
	for _, m := range pattern.FindAllStringSubmatch(text, -1) {
		out = append(out, strings.TrimSpace(m[1]))
	}
	return out
}

func randomInt(max int64) int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(max))
	if err != nil {
		return 0
	}
	return n.Int64()
}

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[randomInt(int64(len(letters)))]
	}
	return string(b)
}

func uuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
