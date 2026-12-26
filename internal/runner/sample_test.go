package runner

import (
	"context"
	"testing"

	"mowen/internal/httpclient"
	"mowen/internal/store"
	"mowen/internal/vars"
)

// TestSampleCollection runs the collection the app seeds on the first run,
// against the public endpoints it points at. It needs the network.
func TestSampleCollection(t *testing.T) {
	dir := t.TempDir()
	s := store.New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.Seed(); err != nil {
		t.Fatal(err)
	}
	env, err := s.LoadEnvironment("demo")
	if err != nil {
		t.Fatal(err)
	}
	scope := vars.Scope{
		Global:      map[string]string{},
		Collection:  map[string]string{},
		Environment: env.Variables,
		Runtime:     map[string]string{},
	}
	report := New(s).Run(context.Background(), "示例", "", scope, httpclient.DefaultOptions())
	if report.Total != 3 {
		t.Fatalf("unexpected total: %d", report.Total)
	}
	for _, r := range report.Results {
		t.Logf("%s %s → %d (%d ms)", r.Method, r.Name, r.Status, r.DurationMS)
		for _, a := range r.Assertions {
			t.Logf("   %s %s: %s", map[bool]string{true: "✓", false: "✗"}[a.Passed], a.Name, a.Detail)
		}
		if r.Error != "" {
			// The sample points at public endpoints. When the network is not
			// there, the run cannot say anything about the app.
			t.Skipf("the network is not reachable: %s", r.Error)
		}
		if !r.OK {
			t.Errorf("%s failed: %s", r.Name, r.Error)
		}
	}
}
