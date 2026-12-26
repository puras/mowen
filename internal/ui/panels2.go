package ui

import (
	"context"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// aiPane is where the AI writes the documentation of a request, suggests
// its assertions and explains its failures. What the model says is shown
// first, and only written to the workspace after the user says so.
func aiPane(st *State) {
	out := st.AIOutput
	task := ui.NewSignal("docs")
	tasks := map[string]string{
		"docs":       "写接口文档",
		"assertions": "推荐断言",
		"explain":    "解释这次失败",
		"mockdata":   "造示例数据",
	}
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16))).Children(func() {
		paneHeader(st, "AI 辅助")
		ui.Row().Style(styRow).Children(func() {
			ui.Select(task, []string{"docs", "assertions", "explain", "mockdata"}).Style(s.Of(s.Width(180))).
				OnChange(func() {})
			ui.Button(func() string {
				if st.AIStreaming.Get() {
					return "生成中…"
				}
				return tasks[task.Get()]
			}).Disabled(func() bool { return st.AIStreaming.Get() }).
				OnClick(func() { st.RunAI(context.Background(), task.Peek()) })
			ui.Spacer()
			ui.Show(func() bool { return st.AIStreaming.Get() }, func() {
				ui.Text("生成中…").Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
			})
		})
		ui.ScrollView().Style(styScroll).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				ui.Text(out).Style(styMonoBlock)
			})
		})
		ui.Row().Style(styRow).Children(func() {
			ui.Button("写入文档").OnClick(func() { st.WriteAIDoc() })
			ui.Button("用作断言").OnClick(func() { st.UseAIAssertions(context.Background()) })
			ui.Button("复制").OnClick(func() {
				ui.Current().Clipboard().SetText(out.Peek())
				st.Toast.Set("已复制")
			})
		})
	})
}

// importPane is where a request comes in from the outside, and where the
// collection goes out.
func importPane(st *State) {
	kind := ui.NewSignal("curl")
	text := ui.NewSignal("")
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16))).Children(func() {
		paneHeader(st, "导入导出")
		ui.Row().Style(styRow).Children(func() {
			ui.Select(kind, []string{"curl", "har", "openapi"}).Style(s.Of(s.Width(160))).OnChange(func() {})
			ui.Button("从文件导入…").OnClick(func() { st.ImportFromFile(context.Background(), kind.Peek()) })
			ui.Spacer()
			ui.Button("导出集合").OnClick(func() { st.ExportCollection() })
			ui.Button("导出 OpenAPI").OnClick(func() { st.ExportOpenAPI() })
			ui.Button("导出 Markdown").OnClick(func() { st.ExportMarkdown() })
		})
		ui.TextArea(text).Style(s.Of(s.Width(s.Fill), s.Height(220), s.Font("monospace"), s.FontSize(12))).
			Placeholder("把 curl / HAR / OpenAPI 粘在这里").OnChange(func() {})
		ui.Row().Style(styRow).Children(func() {
			ui.Button("导入").OnClick(func() { st.ImportText(context.Background(), kind.Peek(), text.Peek()) })
		})
	})
}

// envPane is where the environments are listed and made.
func envPane(st *State) {
	envs := st.Environments
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16))).Children(func() {
		paneHeader(st, "环境")
		ui.Row().Style(styRow).Children(func() {
			ui.Button("新建环境").OnClick(func() { st.NewEnvironment() })
			ui.Spacer()
			ui.Text("当前环境").Style(styLabel)
			ui.Text(st.Env).Style(s.Of(s.FontSize(12), s.TextColor(colAccent)))
		})
		ui.ScrollView().Style(styScroll).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
				ui.For(envs, func(e model.Environment) string { return e.Name }, func(e model.Environment) {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
						ui.Text(e.Name).Style(s.Of(s.FontSize(13), s.TextColor(colText)))
						ui.Text(envSummary(e)).Style(s.Of(s.FontSize(11), s.TextColor(colTextMuted)))
						ui.Spacer()
						ui.Button("使用").OnClick(func() {
							_, _, envSvc, _, _, _, _, _, _ := st.Services()
							if err := envSvc.Use(e.Name); err != nil {
								st.Toast.Set("换不了环境：" + err.Error())
								return
							}
							st.Refresh()
						})
						ui.Button("删除").OnClick(func() {
							_, _, envSvc, _, _, _, _, _, _ := st.Services()
							if err := envSvc.Delete(e.Name); err != nil {
								st.Toast.Set("删不了：" + err.Error())
								return
							}
							st.Refresh()
						})
					})
				})
			})
		})
	})
}

// newPane is where a new request or a new collection is made.
func newPane(st *State) {
	name := ui.NewSignal("")
	folder := ui.NewSignal("")
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16))).Children(func() {
		paneHeader(st, "新建")
		ui.Row().Style(styRow).Children(func() {
			ui.Text("名称").Style(styLabel)
			ui.TextInput(name).Style(styInput).Placeholder("请求名").OnChange(func() {})
		})
		ui.Row().Style(styRow).Children(func() {
			ui.Text("文件夹").Style(styLabel)
			ui.TextInput(folder).Style(styInput).Placeholder("可留空").OnChange(func() {})
		})
		ui.Row().Style(styRow).Children(func() {
			ui.Button("新建请求").OnClick(func() { st.NewRequest(name.Peek(), folder.Peek()) })
			ui.Button("新建集合").OnClick(func() { st.NewCollection(name.Peek()) })
			ui.Button("新建文件夹").OnClick(func() { st.NewFolder(name.Peek(), folder.Peek()) })
		})
	})
}

// envSummary is a short showing of the variables of an environment.
func envSummary(e model.Environment) string {
	keys := make([]string, 0, len(e.Variables))
	for k := range e.Variables {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, "，")
}

// firstLine is the first line of some text, for a short showing.
func firstLine(text string) string {
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		return text[:i]
	}
	return text
}
