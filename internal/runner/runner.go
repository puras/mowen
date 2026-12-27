// Package runner runs a collection or a folder of it and reports the result.
package runner

import (
	"context"
	"strings"
	"time"

	"mowen/internal/assert"
	"mowen/internal/httpclient"
	"mowen/internal/model"
	"mowen/internal/store"
	"mowen/internal/vars"
)

// Runner runs requests against a store.
type Runner struct {
	Store *store.Store
}

// New returns a runner for a store.
func New(s *store.Store) *Runner { return &Runner{Store: s} }

// Entry is one request to run.
type Entry struct {
	Name   string
	Path   string
	Method string
	URL    string
}

// Entries lists the requests of a collection, or of one folder of it.
func (r *Runner) Entries(collection, folder string) ([]Entry, error) {
	tree, err := r.Store.Tree(collection)
	if err != nil {
		return nil, err
	}
	var out []Entry
	var walk func(nodes []model.TreeNode)
	walk = func(nodes []model.TreeNode) {
		for _, n := range nodes {
			if n.Type == model.NodeRequest {
				out = append(out, Entry{Name: n.Name, Path: n.Path, Method: n.Method})
				continue
			}
			if folder != "" && !strings.HasPrefix(n.Path, folder) {
				continue
			}
			walk(n.Children)
		}
	}
	if folder != "" {
		// only the folder and what is under it
		for _, n := range tree {
			if n.Type == model.NodeFolder && (n.Path == folder || strings.HasPrefix(n.Path, folder+"/")) {
				walk([]model.TreeNode{n})
			}
		}
	} else {
		walk(tree)
	}
	return out, nil
}

// Run sends every request of a collection, or of one folder of it, and
// returns the report.
func (r *Runner) Run(ctx context.Context, collection, folder string, scope vars.Scope, opts httpclient.Options) model.RunReport {
	started := time.Now()
	report := model.RunReport{StartedAt: started.UTC().Format(time.RFC3339), Results: []model.RunResult{}}
	entries, err := r.Entries(collection, folder)
	if err != nil {
		report.Failed++
		report.Results = append(report.Results, model.RunResult{OK: false, Error: err.Error()})
		return report
	}
	for _, e := range entries {
		if ctx.Err() != nil {
			break
		}
		req, err := r.Store.LoadRequest(collection, e.Path)
		if err != nil {
			report.Failed++
			report.Results = append(report.Results, model.RunResult{Name: e.Name, Path: e.Path, OK: false, Error: err.Error()})
			continue
		}
		result := model.RunResult{Name: req.Name, Path: e.Path, Method: req.Method, URL: req.URL}
		if result.Name == "" {
			result.Name = e.Name
		}
		res, err := httpclient.Send(ctx, req, scope, opts)
		if err != nil && res.Response.Error == "" {
			// The request was not sent at all: say why, or the
			// result would look like a request that came back
			// with nothing.
			res.Response.Error = err.Error()
		}
		result.Status = res.Response.Status
		result.DurationMS = res.Response.DurationMS
		result.Error = res.Response.Error
		result.Assertions = assert.Evaluate(req, res.Response)
		result.OK = res.Response.Error == "" && allPassed(result.Assertions)
		if result.OK {
			report.Passed++
		} else {
			report.Failed++
		}
		report.Total++
		report.Results = append(report.Results, result)
	}
	report.DurationMS = time.Since(started).Milliseconds()
	return report
}

func allPassed(results []model.AssertionResult) bool {
	for _, r := range results {
		if !r.Passed {
			return false
		}
	}
	return true
}
