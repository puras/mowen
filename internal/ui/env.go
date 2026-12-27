package ui

import (
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mowen/internal/model"
)

// envrow is one variable of an environment: the name the requests use
// it by, and the value it has.
type envrow struct {
	ID    int
	Key   string
	Value string
}

// Equal says that two lines are the same line when they have the same
// ID: the text in them changes while the user types, and the line is
// not rebuilt under the user's hands.
func (r envrow) Equal(b envrow) bool { return r.ID == b.ID }

// envOptions are the names of the environments, with an empty name at
// the head for "no environment at all".
func envOptions(st *State) []string {
	out := []string{""}
	for _, e := range st.Environments.Peek() {
		out = append(out, e.Name)
	}
	return out
}

// envName says how an environment is shown in the drop-down.
func envName(name string) string {
	if name == "" {
		return "环境 · 未选择"
	}
	return "环境 · " + name
}

// envPane is where the environments are listed and made. An environment
// works for the whole workspace: it has nothing to do with the
// collections, so every request uses it.
func envPane(st *State) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16))).Children(func() {
		paneHeader(st, "环境")
		ui.Row().Style(styRow).Children(func() {
			ui.Button("新建环境").OnClick(func() { st.NewEnvironment() })
			ui.Spacer()
			ui.Text("当前环境").Style(styLabel)
			// The drop-down picks the environment in use: the
			// requests take their variables from it.
			ui.SelectNamed(st.Env, func() []string { return envOptions(st) }, envName).
				Style(s.Of(s.Width(200))).OnChange(func() { st.UseEnv(st.Env.Peek()) })
		})
		ui.Text("环境对整个工作区生效，与集合无关。请求里的 {{变量名}} 用当前环境的变量替换。").
			Style(s.Of(s.FontSize(12), s.TextColor(colTextMuted)))
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16))).Children(func() {
			// The environments are on the left, and the variables
			// of the one being edited on the right.
			ui.Column().Style(s.Of(s.Width(340), s.Height(s.Fill), s.Gap(6))).Children(func() {
				ui.ScrollView().Style(styScroll).Children(func() {
					ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(10))).Children(func() {
						ui.For(st.Environments, func(e model.Environment) string { return e.Name }, func(e model.Environment) {
							envCard(st, e)
						})
					})
				})
			})
			envVarsPane(st)
		})
	})
}

// envCard is one environment in the list: its name, what is in it, and
// what can be done with it.
func envCard(st *State, e model.Environment) {
	// The environment in use says so, and cannot be taken again.
	inUse := func() bool { return st.Env.Peek() == e.Name }
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
			ui.Text(e.Name).Style(s.Of(
				s.FontSize(13),
				s.TextColor(colText),
				s.When(inUse, s.TextColor(colAccent), s.FontWeight(s.Semibold)),
			))
			ui.Spacer()
			ui.Show(inUse, func() {
				ui.Text("使用中").Style(s.Of(s.FontSize(11), s.TextColor(colAccent)))
			})
		})
		ui.Text(envSummary(e)).Style(s.Of(s.FontSize(11), s.TextColor(colTextMuted)))
		ui.Row().Style(styRow).Children(func() {
			ui.Button("使用").Disabled(inUse).OnClick(func() { st.UseEnv(e.Name) })
			ui.Button("变量").OnClick(func() { st.EditEnvVars(e.Name) })
			ui.Button("重命名").OnClick(func() { st.AskRenameEnv(e.Name) })
			ui.Button("删除").OnClick(func() {
				st.AskConfirm("删掉环境「"+e.Name+"」和它的变量？", func() { st.DeleteEnv(e.Name) })
			})
		})
	})
}

// envVarsPane is where the variables of the environment being edited
// are: their names and their values, which are kept as they are typed.
func envVarsPane(st *State) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8))).Children(func() {
		ui.Row().Style(styRow).Children(func() {
			ui.Text(func() string {
				if name := st.EnvEdit.Peek(); name != "" {
					return "「" + name + "」的变量"
				}
				return "变量"
			}).Style(styLabel)
			ui.Spacer()
			ui.Button("添加变量").OnClick(func() { st.AddEnvVar() })
		})
		ui.Text("变量的值写在这里，请求里用 {{变量名}} 引用；改了就存下来。").
			Style(s.Of(s.FontSize(11), s.TextColor(colTextMuted)))
		ui.ScrollView().Style(styScroll).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
				ui.For(st.EnvRows, func(r envrow) int { return r.ID }, func(r envrow) {
					envVarRow(st, r)
				})
			})
		})
	})
}

// envVarRow is one variable of the environment being edited.
func envVarRow(st *State, r envrow) {
	// The text the user types goes into its own signal, and the
	// environment is written back when it changes. The line itself is
	// not rebuilt: a line that is rebuilt takes the focus away from
	// the box being typed in.
	edit := func(set func(*envrow)) {
		st.SetEnvVars(changeEnvRow(st.EnvRows.Peek(), r.ID, set))
	}
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
		ui.TextInput(st.EnvCellSignal(r.ID, "key")).Style(s.Of(s.Width(180))).Placeholder("变量名").
			OnChange(func() { edit(func(x *envrow) { x.Key = st.EnvCellSignal(r.ID, "key").Peek() }) })
		ui.TextInput(st.EnvCellSignal(r.ID, "value")).Style(styInput).Placeholder("值").
			OnChange(func() { edit(func(x *envrow) { x.Value = st.EnvCellSignal(r.ID, "value").Peek() }) })
		ui.Button("删除").OnClick(func() {
			st.SetEnvVars(dropEnvRow(st.EnvRows.Peek(), r.ID))
		})
	})
}

// changeEnvRow returns the variables with one of them changed.
func changeEnvRow(rows []envrow, id int, set func(*envrow)) []envrow {
	out := append([]envrow(nil), rows...)
	for i := range out {
		if out[i].ID == id {
			set(&out[i])
			break
		}
	}
	return out
}

// dropEnvRow returns the variables without one of them.
func dropEnvRow(rows []envrow, id int) []envrow {
	out := make([]envrow, 0, len(rows))
	for _, r := range rows {
		if r.ID != id {
			out = append(out, r)
		}
	}
	return out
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

// missingText says which variables the request uses and that nothing
// defines, and where they would come from.
func missingText(st *State) string {
	names := st.Missing.Get()
	if len(names) == 0 {
		return ""
	}
	where := "现在没有用环境"
	if env := st.Env.Get(); env != "" {
		where = "环境「" + env + "」里没有"
	}
	return "变量 " + strings.Join(names, "、") + " 没有定义（" + where + "）"
}

// UseEnv puts an environment in use: the requests take their variables
// from it.
func (s *State) UseEnv(name string) {
	_, _, envSvc, _, _, _, _, _ := s.Services()
	err := envSvc.Use(name)
	// The environment is in use, even when the workspace could not
	// keep it: the window says which one it is.
	s.Env.Set(name)
	s.Refresh()
	s.RefreshMissing()
	if err != nil {
		s.Toast.Set("环境换了，但工作区没记住：" + err.Error())
		return
	}
	if name == "" {
		s.Toast.Set("不再用环境")
		return
	}
	s.Toast.Set("已切到环境「" + name + "」")
}

// DeleteEnv removes an environment.
func (s *State) DeleteEnv(name string) {
	_, _, envSvc, _, _, _, _, _ := s.Services()
	if err := envSvc.Delete(name); err != nil {
		s.Toast.Set("删不了：" + err.Error())
		return
	}
	if s.Env.Peek() == name {
		_ = envSvc.Use("")
		s.Env.Set("")
	}
	if s.EnvEdit.Peek() == name {
		s.EnvEdit.Set("")
		s.EnvRows.Set(nil)
	}
	s.Refresh()
	s.Toast.Set("已删环境「" + name + "」")
}

// EditEnvVars shows the variables of an environment, so they can be
// changed.
func (s *State) EditEnvVars(name string) {
	s.EnvEdit.Set(name)
	if name == "" {
		s.EnvRows.Set(nil)
		return
	}
	_, _, envSvc, _, _, _, _, _ := s.Services()
	env, err := envSvc.Load(name)
	if err != nil {
		s.Toast.Set("读不了环境：" + err.Error())
		return
	}
	keys := make([]string, 0, len(env.Variables))
	for k := range env.Variables {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := make([]envrow, 0, len(keys))
	for _, k := range keys {
		rows = append(rows, envrow{ID: s.nextID(), Key: k, Value: env.Variables[k]})
	}
	s.EnvRows.Set(rows)
	s.syncEnvCells(rows)
}

// AddEnvVar adds a line for a new variable of the environment being
// edited.
func (s *State) AddEnvVar() {
	if s.EnvEdit.Peek() == "" {
		s.Toast.Set("先选一个环境")
		return
	}
	rows := append(append([]envrow(nil), s.EnvRows.Peek()...), envrow{ID: s.nextID()})
	s.SetEnvVars(rows)
}

// SetEnvVars writes the variables of the environment being edited, and
// keeps them on the disk.
func (s *State) SetEnvVars(rows []envrow) {
	s.EnvRows.Set(rows)
	name := s.EnvEdit.Peek()
	if name == "" {
		return
	}
	_, _, envSvc, _, _, _, _, _ := s.Services()
	env, err := envSvc.Load(name)
	if err != nil {
		s.Toast.Set("读不了环境：" + err.Error())
		return
	}
	old := map[string]bool{}
	for k := range env.Variables {
		old[k] = true
	}
	vars := map[string]string{}
	for _, r := range rows {
		key := strings.TrimSpace(r.Key)
		if key == "" {
			continue
		}
		vars[key] = r.Value
	}
	env.Variables = vars
	if err := envSvc.Save(env); err != nil {
		s.Toast.Set("存不了：" + err.Error())
		return
	}
	// The variables of the environment in use changed: the request
	// being edited may use them.
	s.RefreshMissing()
	// The list of the environments shows the names of the variables,
	// so it is read again when those change: a list that is rebuilt
	// while the user is typing takes the focus away.
	if !sameKeys(old, vars) {
		s.Environments.Set(envSvc.List())
	}
}

// sameKeys reports whether two sets of names are the same.
func sameKeys(a map[string]bool, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range b {
		if !a[k] {
			return false
		}
	}
	return true
}
