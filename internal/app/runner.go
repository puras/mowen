package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"mowen/internal/httpclient"
	"mowen/internal/model"
	"mowen/internal/runner"
)

// Runner service: runs a collection and reports the result.
type RunnerService struct{ App *App }

// Run sends every request of a collection, or of one folder of it.
func (r RunnerService) Run(ctx context.Context, collection, folder string) (model.RunReport, error) {
	cfg := r.App.store.LoadConfig()
	opts := httpclient.DefaultOptions()
	opts.Proxy = cfg.Proxy
	if cfg.Timeout > 0 {
		opts.Timeout = time.Duration(cfg.Timeout) * time.Second
	}
	scope := r.App.scope(r.App.currentEnv())
	// A pre script may set a runtime variable: the requests that follow in
	// the same run get it.
	opts.SetVar = func(name, value string) {
		scope.Runtime[name] = value
	}
	run := runner.New(r.App.store)
	report := run.Run(ctx, collection, folder, scope, opts)
	return report, nil
}

// Entries lists the requests a run would send.
func (r RunnerService) Entries(collection, folder string) ([]runner.Entry, error) {
	return runner.New(r.App.store).Entries(collection, folder)
}

// ReportMarkdown renders a report as Markdown.
func (r RunnerService) ReportMarkdown(report model.RunReport) string {
	var b strings.Builder
	b.WriteString("# 运行报告\n\n")
	fmt.Fprintf(&b, "- 开始时间：%s\n", report.StartedAt)
	fmt.Fprintf(&b, "- 耗时：%d ms\n", report.DurationMS)
	fmt.Fprintf(&b, "- 共 %d 条，通过 %d 条，失败 %d 条\n\n", report.Total, report.Passed, report.Failed)
	for _, res := range report.Results {
		mark := "✅"
		if !res.OK {
			mark = "❌"
		}
		fmt.Fprintf(&b, "## %s %s %s\n\n", mark, res.Method, res.Name)
		fmt.Fprintf(&b, "- URL: %s\n", res.URL)
		fmt.Fprintf(&b, "- 状态码：%d\n", res.Status)
		fmt.Fprintf(&b, "- 耗时：%d ms\n", res.DurationMS)
		if res.Error != "" {
			fmt.Fprintf(&b, "- 错误：%s\n", res.Error)
		}
		if len(res.Assertions) > 0 {
			b.WriteString("\n| 断言 | 结果 | 说明 |\n| --- | --- | --- |\n")
			for _, a := range res.Assertions {
				state := "✅"
				if !a.Passed {
					state = "❌"
				}
				fmt.Fprintf(&b, "| %s | %s | %s |\n", a.Name, state, a.Detail)
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// ReportJSON renders a report as JSON.
func (r RunnerService) ReportJSON(report model.RunReport) string {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(data)
}
