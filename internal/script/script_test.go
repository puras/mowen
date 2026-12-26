package script

import (
	"testing"

	"mowen/internal/model"
	"mowen/internal/vars"
)

func TestPreScriptSetsRuntimeVariables(t *testing.T) {
	scope := vars.Scope{
		Global:      map[string]string{},
		Collection:  map[string]string{},
		Environment: map[string]string{},
		Runtime:     map[string]string{},
	}
	var set []string
	err := Run(`setVar("id", "42")`, model.Request{Method: "GET", URL: "https://example.com"}, nil, scope, func(name, value string) {
		set = append(set, name+"="+value)
	})
	if err != nil {
		t.Fatal(err)
	}
	if scope.Runtime["id"] != "42" {
		t.Fatalf("the runtime variable was not set: %+v", scope.Runtime)
	}
	if len(set) != 1 || set[0] != "id=42" {
		t.Fatalf("unexpected callback: %v", set)
	}
}

func TestPostScriptReadsTheResponse(t *testing.T) {
	scope := vars.Scope{
		Global:      map[string]string{},
		Collection:  map[string]string{},
		Environment: map[string]string{},
		Runtime:     map[string]string{},
	}
	resp := &model.Response{Status: 201, Body: `{"id":7}`}
	err := Run(`if (status === 201 && json.id === 7) { setVar("created", "yes") }`, model.Request{}, resp, scope, nil)
	if err != nil {
		t.Fatal(err)
	}
	if scope.Runtime["created"] != "yes" {
		t.Fatalf("the runtime variable was not set: %+v", scope.Runtime)
	}
}

func TestScriptMayReturnAtTheTopLevel(t *testing.T) {
	scope := vars.Scope{
		Global:      map[string]string{},
		Collection:  map[string]string{},
		Environment: map[string]string{},
		Runtime:     map[string]string{},
	}
	err := Run(`return 1`, model.Request{}, nil, scope, nil)
	if err != nil {
		t.Fatalf("a top level return should work: %v", err)
	}
}
