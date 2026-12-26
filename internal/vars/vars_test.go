package vars

import (
	"strings"
	"testing"
)

func scope() Scope {
	return Scope{
		Global:      map[string]string{"g": "global"},
		Collection:  map[string]string{"c": "collection"},
		Environment: map[string]string{"e": "environment"},
		Runtime:     map[string]string{"r": "runtime"},
	}
}

func TestResolveUsesTheHighestScope(t *testing.T) {
	s := scope()
	s.Runtime["e"] = "runtime wins"
	out, missing := s.Resolve("{{g}} {{c}} {{e}} {{r}}")
	if out != "global collection runtime wins runtime" {
		t.Fatalf("unexpected result: %q", out)
	}
	if len(missing) != 0 {
		t.Fatalf("unexpected missing: %v", missing)
	}
}

func TestResolveReportsTheUnknownVariables(t *testing.T) {
	out, missing := scope().Resolve("https://api.example.com/{{baseUrl}}/users")
	if out != "https://api.example.com/{{baseUrl}}/users" {
		t.Fatalf("the unknown variable was replaced: %q", out)
	}
	if len(missing) != 1 || missing[0] != "baseUrl" {
		t.Fatalf("unexpected missing: %v", missing)
	}
}

func TestResolveKnowsTheBuiltins(t *testing.T) {
	out, missing := scope().Resolve("{{$uuid}} {{$randomInt}}")
	if len(missing) != 0 {
		t.Fatalf("a builtin was reported missing: %v", missing)
	}
	if strings.Contains(out, "{{") {
		t.Fatalf("a builtin was not replaced: %q", out)
	}
}

func TestNamesListsEveryVariable(t *testing.T) {
	names := Names("{{a}} {{ b }}")
	if len(names) != 2 || names[0] != "a" || names[1] != "b" {
		t.Fatalf("unexpected names: %v", names)
	}
}
