package runner

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"mowen/internal/httpclient"
	"mowen/internal/model"
	"mowen/internal/store"
	"mowen/internal/vars"
)

func TestRunChecksAssertions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":7,"name":"mowen"}`))
	}))
	defer srv.Close()

	dir := t.TempDir()
	s := store.New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateCollection("c"); err != nil {
		t.Fatal(err)
	}
	ok := model.Request{
		Name:   "通过",
		Method: "GET",
		URL:    srv.URL + "/thing",
		Assertions: []model.Assertion{
			{Type: model.AssertStatus, Operator: "eq", Value: "200", Enabled: true},
			{Type: model.AssertJSONPath, Operator: "eq", Path: "$.name", Value: "mowen", Enabled: true},
		},
	}
	bad := model.Request{
		Name:   "失败",
		Method: "GET",
		URL:    srv.URL + "/thing",
		Assertions: []model.Assertion{
			{Type: model.AssertStatus, Operator: "eq", Value: "404", Enabled: true},
		},
	}
	if err := s.SaveRequest("c", "ok.json", ok); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveRequest("c", "bad.json", bad); err != nil {
		t.Fatal(err)
	}

	run := New(s)
	report := run.Run(context.Background(), "c", "", vars.Scope{
		Global:      map[string]string{},
		Collection:  map[string]string{},
		Environment: map[string]string{},
		Runtime:     map[string]string{},
	}, httpclient.DefaultOptions())

	if report.Total != 2 {
		t.Fatalf("unexpected total: %d", report.Total)
	}
	if report.Passed != 1 || report.Failed != 1 {
		t.Fatalf("unexpected result: passed %d failed %d", report.Passed, report.Failed)
	}
	var failed *model.RunResult
	for i := range report.Results {
		if report.Results[i].Name == "失败" {
			failed = &report.Results[i]
		}
	}
	if failed == nil {
		t.Fatal("the failing request is not in the report")
	}
	if len(failed.Assertions) != 1 || failed.Assertions[0].Passed {
		t.Fatalf("the assertion was not checked: %v", failed.Assertions)
	}
}
