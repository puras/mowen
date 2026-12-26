package ui

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// settingsPane is where the AI, the timeout, the proxy and the workspace
// are set.
func settingsPane(st *State) {
	w, _, _, _, _, _, aiSvc, _, _ := st.Services()
	cfg := w.Config()
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16))).Children(func() {
		paneHeader(st, "设置")
		ui.ScrollView().Style(styScroll).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(12))).Children(func() {
				ui.Text("AI").Style(styLabel)
				aiEnabled := ui.NewSignal(cfg.AI.Enabled)
				ui.Row().Style(styRow).Children(func() {
					ui.Checkbox(aiEnabled, "启用 AI").OnChange(func() {
						cfg.AI.Enabled = aiEnabled.Peek()
						_ = w.SaveConfig(cfg)
					})
				})
				provider := ui.NewSignal(cfg.AI.Provider)
				ui.Row().Style(styRow).Children(func() {
					ui.Text("服务商").Style(styLabel)
					ui.Select(provider, []string{"openai", "anthropic", "ollama"}).Style(s.Of(s.Width(180))).
						OnChange(func() {
							cfg.AI.Provider = provider.Peek()
							_ = w.SaveConfig(cfg)
						})
				})
				model := ui.NewSignal(cfg.AI.Model)
				ui.Row().Style(styRow).Children(func() {
					ui.Text("模型").Style(styLabel)
					ui.TextInput(model).Style(styInput).Placeholder("gpt-4o-mini").OnChange(func() {
						cfg.AI.Model = model.Peek()
						_ = w.SaveConfig(cfg)
					})
				})
				baseURL := ui.NewSignal(cfg.AI.BaseURL)
				ui.Row().Style(styRow).Children(func() {
					ui.Text("接口地址").Style(styLabel)
					ui.TextInput(baseURL).Style(styInput).Placeholder("https://api.openai.com/v1").OnChange(func() {
						cfg.AI.BaseURL = baseURL.Peek()
						_ = w.SaveConfig(cfg)
					})
				})
				key := ui.NewSignal("")
				ui.Row().Style(styRow).Children(func() {
					ui.Text("API Key").Style(styLabel)
					ui.TextInput(key).Style(styInput).Placeholder("存进系统钥匙串，不进 git").OnChange(func() {})
					ui.Button("保存 Key").OnClick(func() {
						if err := aiSvc.SetKey(key.Peek()); err != nil {
							st.Toast.Set("存不了 Key：" + err.Error())
							return
						}
						key.Set("")
						st.Toast.Set("Key 已存进系统钥匙串")
					})
					ui.Text(func() string {
						if aiSvc.HasKey() {
							return "已有 Key"
						}
						return "没有 Key"
					}).Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
				})
				redact := ui.NewSignal(cfg.AI.Redact || cfg.Redact)
				ui.Row().Style(styRow).Children(func() {
					ui.Checkbox(redact, "默认脱敏 Authorization、Cookie、key、token、secret").OnChange(func() {
						cfg.Redact = redact.Peek()
						cfg.AI.Redact = redact.Peek()
						_ = w.SaveConfig(cfg)
					})
				})

				ui.Divider()
				ui.Text("网络").Style(styLabel)
				timeout := ui.NewSignal(itoa(cfg.Timeout))
				ui.Row().Style(styRow).Children(func() {
					ui.Text("超时（秒）").Style(styLabel)
					ui.TextInput(timeout).Style(s.Of(s.Width(120))).OnChange(func() {
						cfg.Timeout = atoi(timeout.Peek())
						_ = w.SaveConfig(cfg)
					})
				})
				proxy := ui.NewSignal(cfg.Proxy)
				ui.Row().Style(styRow).Children(func() {
					ui.Text("代理").Style(styLabel)
					ui.TextInput(proxy).Style(styInput).Placeholder("http://127.0.0.1:7890").OnChange(func() {
						cfg.Proxy = proxy.Peek()
						_ = w.SaveConfig(cfg)
					})
				})

				ui.Divider()
				ui.Text("工作区").Style(styLabel)
				ui.Row().Style(styRow).Children(func() {
					ui.Text(st.Workspace).Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
				})
				ui.Row().Style(styRow).Children(func() {
					ui.Button("打开工作区…").OnClick(func() {
						_, _, _, _, _, _, _, _, desktop := st.Services()
						path, err := desktop.ChooseWorkspace(context.Background())
						if err != nil {
							st.Toast.Set("打不开：" + err.Error())
							return
						}
						if err := w.Open(path); err != nil {
							st.Toast.Set("打不开：" + err.Error())
							return
						}
						_ = w.Remember()
						st.Workspace.Set(w.Root())
						st.Refresh()
					})
					ui.Button("回到主界面").OnClick(func() { st.Panel.Set("") })
				})
			})
		})
	})
}

// paneHeader is the line at the top of a pane, with the way back.
func paneHeader(st *State, title string) {
	ui.Row().Style(styRow).Children(func() {
		ui.Text(title).Style(styTitle)
		ui.Spacer()
		ui.Button("关闭").OnClick(func() { st.Panel.Set("") })
	})
}

// runnerPane shows what came out of the last run of a collection.
func runnerPane(st *State) {
	report := st.Report
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16))).Children(func() {
		paneHeader(st, "运行结果")
		ui.Row().Style(styRow).Children(func() {
			ui.Show(func() bool { return st.Running.Get() }, func() {
				ui.Text("运行中…").Style(s.Of(s.FontSize(13), s.TextColor(colAccent)))
			})
			ui.Text(func() string {
				r := report.Get()
				return itoa(r.Total) + " 条，通过 " + itoa(r.Passed) + " 条，失败 " + itoa(r.Failed) + " 条"
			}).Style(s.Of(s.FontSize(13), s.TextColor(colText)))
			ui.Spacer()
			ui.Button("复制 Markdown").OnClick(func() {
				_, _, _, _, _, runner, _, _, _ := st.Services()
				md := runner.ReportMarkdown(report.Peek())
				ui.Current().Clipboard().SetText(md)
				st.Toast.Set("已复制")
			})
			ui.Button(func() string {
				if st.Running.Get() {
					return "重新运行中…"
				}
				return "重新运行"
			}).Disabled(func() bool { return st.Running.Get() }).
				OnClick(func() { st.RunCollection(context.Background()) })
		})
		ui.ScrollView().Style(styScroll).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
				// While the run is on, the requests it is about to send are
				// listed, so the window shows the work instead of waiting
				// for the last answer.
				ui.For(func() []model.RunResult {
					if st.Running.Get() {
						if p := st.Pending.Peek(); len(p) > 0 {
							return p
						}
					}
					return st.Results.Peek()
				}, func(r model.RunResult) string { return r.Path }, func(r model.RunResult) {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
						ui.Text(func() string {
							if st.Running.Get() && st.Pending.Peek() != nil {
								return "·"
							}
							return resultMark(r.OK)
						}).Style(s.Of(s.TextColor(passedColor(r.OK)), s.Width(16)))
						ui.Text(r.Name).Style(s.Of(s.FontSize(13), s.TextColor(colText)))
						ui.Text(r.Error).Style(s.Of(s.FontSize(11), s.TextColor(colTextMuted)))
					})
				})
			})
		})
	})
}

// historyPane shows the requests that were sent.
func historyPane(st *State) {
	history := st.History
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16))).Children(func() {
		paneHeader(st, "历史")
		ui.Row().Style(styRow).Children(func() {
			ui.Text(func() string { return itoa(len(history.Get())) + " 条记录" }).
				Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
			ui.Spacer()
			ui.Button("清空").OnClick(func() {
				_, _, _, _, hist, _, _, _, _ := st.Services()
				if err := hist.Clear(); err != nil {
					st.Toast.Set("清不了：" + err.Error())
					return
				}
				history.Set(nil)
			})
		})
		ui.ScrollView().Style(styScroll).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
				ui.For(history, func(h model.HistoryItem) string { return h.Time + h.Method + h.URL }, func(h model.HistoryItem) {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
						ui.Text(h.Method).Style(s.Of(s.FontSize(11), s.TextColor(methodColor(h.Method)), s.Width(50)))
						ui.Text(h.URL).Style(s.Of(s.FontSize(12), s.TextColor(colText)))
						ui.Spacer()
						ui.Text(func() string { return itoa(h.Status) }).Style(s.Of(s.FontSize(11), s.TextColor(statusColor(h.Status))))
					})
				})
			})
		})
	})
}
