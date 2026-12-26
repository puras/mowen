package assert

import (
	"testing"

	"mowen/internal/model"
)

func response(status int, body string) model.Response {
	return model.Response{
		Status:    status,
		Body:      body,
		DurationMS: 12,
		Headers:   map[string][]string{"Content-Type": {"application/json"}},
	}
}

func TestEvaluateRunsEveryEnabledAssertion(t *testing.T) {
	req := model.Request{
		Assertions: []model.Assertion{
			{Type: model.AssertStatus, Operator: OpEQ, Value: "200", Enabled: true},
			{Type: model.AssertTime, Operator: OpLT, Value: "1000", Enabled: true},
			{Type: model.AssertHeader, Operator: OpEQ, Path: "Content-Type", Value: "application/json", Enabled: true},
			{Type: model.AssertJSONPath, Operator: OpEQ, Path: "$.id", Value: "42", Enabled: true},
			{Type: model.AssertContains, Operator: OpContains, Value: "hello", Enabled: true},
			{Type: model.AssertRegex, Operator: OpMatches, Value: `hel+o`, Enabled: true},
			{Type: model.AssertStatus, Operator: OpEQ, Value: "500", Enabled: false},
		},
	}
	results := Evaluate(req, response(200, `{"id":42,"greeting":"hello"}`))
	if len(results) != 6 {
		t.Fatalf("unexpected count: %d", len(results))
	}
	for _, r := range results {
		if !r.Passed {
			t.Errorf("%s did not pass: %s", r.Name, r.Detail)
		}
	}
}

func TestEvaluateFailsWhenTheValueIsDifferent(t *testing.T) {
	req := model.Request{
		Assertions: []model.Assertion{
			{Type: model.AssertStatus, Operator: OpEQ, Value: "201", Enabled: true},
			{Type: model.AssertJSONPath, Operator: OpExists, Path: "$.missing", Enabled: true},
		},
	}
	results := Evaluate(req, response(200, `{"id":42}`))
	if len(results) != 2 {
		t.Fatalf("unexpected count: %d", len(results))
	}
	for _, r := range results {
		if r.Passed {
			t.Errorf("%s should not pass", r.Name)
		}
	}
}

func TestContainsWithoutAnOperatorMeansContains(t *testing.T) {
	req := model.Request{
		Assertions: []model.Assertion{
			{Type: model.AssertContains, Value: "hello", Enabled: true},
		},
	}
	results := Evaluate(req, response(200, `{"greeting":"hello"}`))
	if len(results) != 1 || !results[0].Passed {
		t.Fatalf("contains without an operator should pass: %+v", results)
	}
}

func TestScriptAssertionRunsInTheSandbox(t *testing.T) {
	req := model.Request{
		Assertions: []model.Assertion{
			{Type: model.AssertScript, Script: "return status === 200 && json.id === 42", Enabled: true},
		},
	}
	results := Evaluate(req, response(200, `{"id":42}`))
	if len(results) != 1 || !results[0].Passed {
		t.Fatalf("the script assertion did not pass: %+v", results)
	}
}

func TestLookupJSONWalksThePath(t *testing.T) {
	body := `{"data":{"items":[{"id":7}]}}`
	value, ok := lookupJSON(body, "$.data.items[0].id")
	if !ok {
		t.Fatal("the path was not found")
	}
	if value != float64(7) {
		t.Fatalf("unexpected value: %v", value)
	}
}
