// Package app holds the services the frontend calls: the workspace, the
// requests, the environments, the HTTP client, the runner and the AI.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"mowen/internal/model"
	"mowen/internal/store"
	"mowen/internal/vars"
)

// App is the state shared by every service.
type App struct {
	mu         sync.RWMutex
	store      *store.Store
	env        string
	runtime    map[string]string
	collection map[string]string
}

// New returns an app with an empty workspace.
func New() *App {
	return &App{
		store:      store.New(""),
		runtime:    map[string]string{},
		collection: map[string]string{},
	}
}

// Store returns the workspace store.
func (a *App) Store() *store.Store { return a.store }

// Workspace service: the workspace on disk and its collections.
type Workspace struct{ App *App }

// Root returns the path of the workspace.
func (w Workspace) Root() string { return w.App.store.Root() }

// Open points the app at a workspace directory. Nothing is put into it:
// a workspace is what the user makes in it. The sample is only written
// when the user asks for it, on a workspace being made.
func (w Workspace) Open(path string) error {
	if err := w.App.store.Open(path); err != nil {
		return err
	}
	w.App.loadEnv()
	return nil
}

// Create makes a new workspace at the path, empty: nothing is put in it
// but its folders, so what is in it is what the user makes. A path that
// holds a workspace already is opened, not made again.
func (w Workspace) Create(path string, sample bool) error {
	if path == "" {
		return errors.New("没有指定工作区")
	}
	if w.IsWorkspace(path) {
		return w.open(path, sample)
	}
	if entries, err := os.ReadDir(path); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s 里已经有东西了", path)
	}
	return w.open(path, sample)
}

// IsWorkspace tells whether the path holds a workspace already.
func (w Workspace) IsWorkspace(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(filepath.Join(path, "collections"))
	return err == nil && info.IsDir()
}

// open points the app at the workspace and seeds it when it should have
// the sample in it.
func (w Workspace) open(path string, sample bool) error {
	if err := w.App.store.Open(path); err != nil {
		return err
	}
	w.App.loadEnv()
	if !sample {
		return nil
	}
	return w.App.store.Seed()
}

// HomePath is where a new workspace goes when the user names it: in the
// home directory of the user, unless the name is a path of its own.
func (w Workspace) HomePath(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("还没有名字")
	}
	if filepath.IsAbs(name) {
		return name, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, name), nil
}

// DefaultPath is the workspace the app would open when there is none.
func (w Workspace) DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "mowen"), nil
}

// Exists tells whether there is something at the path.
func (w Workspace) Exists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

// OpenDefault opens a workspace in the home directory of the user.
func (w Workspace) OpenDefault() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(home, "mowen")
	if err := w.App.store.Open(path); err != nil {
		return "", err
	}
	return path, nil
}

// LastWorkspace returns the workspace of the last session, if there is one.
func (w Workspace) LastWorkspace() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	path := filepath.Join(home, ".mowen", "workspace")
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// Remember stores the workspace path for the next session.
func (w Workspace) Remember() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".mowen")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "workspace"), []byte(w.App.store.Root()), 0o644)
}

// uiFile is the file that keeps what the window looks like between the
// sessions. It is not in the workspace: how wide the sidebar is belongs
// to the app, not to the work.
const uiFile = "ui.json"

// uiState is what the window keeps between the sessions.
type uiState struct {
	SidebarWidth float32 `json:"sidebarWidth,omitempty"`
}

// uiState reads what the window keeps between the sessions.
func (a *App) uiState() uiState {
	home, err := os.UserHomeDir()
	if err != nil {
		return uiState{}
	}
	data, err := os.ReadFile(filepath.Join(home, ".mowen", uiFile))
	if err != nil {
		return uiState{}
	}
	var out uiState
	_ = json.Unmarshal(data, &out)
	return out
}

// SetSidebarWidth keeps the width of the sidebar for the next session.
func (a *App) SetSidebarWidth(width float32) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	dir := filepath.Join(home, ".mowen")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	state := a.uiState()
	state.SidebarWidth = width
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, uiFile), append(data, '\n'), 0o644)
}

// SidebarWidth is the width the sidebar had the last time the app was
// open.
func (a *App) SidebarWidth() float32 {
	return a.uiState().SidebarWidth
}

// Config returns the configuration of the workspace.
func (w Workspace) Config() model.Config { return w.App.store.LoadConfig() }

// SaveConfig writes the configuration of the workspace.
func (w Workspace) SaveConfig(cfg model.Config) error { return w.App.store.SaveConfig(cfg) }

// Collections lists the collections of the workspace.
func (w Workspace) Collections() []string { return w.App.store.ListCollections() }

// Tree returns the tree of a collection.
func (w Workspace) Tree(collection string) ([]model.TreeNode, error) {
	return w.App.store.Tree(collection)
}

// TreeAll returns the tree of the whole workspace: the collections are
// the roots of it.
func (w Workspace) TreeAll() ([]model.TreeNode, error) {
	return w.App.store.TreeAll()
}

// CreateCollection makes a new collection.
func (w Workspace) CreateCollection(name string) error {
	return w.App.store.CreateCollection(name)
}

// DeleteCollection removes a collection.
func (w Workspace) DeleteCollection(name string) error {
	return w.App.store.DeleteCollection(name)
}

// CreateFolder makes a folder inside a collection.
func (w Workspace) CreateFolder(collection, parent, name string) (string, error) {
	return w.App.store.CreateFolder(collection, parent, name)
}

// RenameEntry renames a request or a folder.
func (w Workspace) RenameEntry(collection, path, name string) (string, error) {
	return w.App.store.RenameEntry(collection, path, name)
}

// MoveEntry moves a request or a folder to another folder.
func (w Workspace) MoveEntry(collection, path, target string) (string, error) {
	return w.App.store.MoveEntry(collection, path, target)
}

// CopyEntry copies a request or a folder into a folder of the collection.
func (w Workspace) CopyEntry(collection, path, target string) (string, error) {
	return w.App.store.CopyEntry(collection, path, target)
}

// DeleteEntry removes a request or a folder.
func (w Workspace) DeleteEntry(collection, path string) error {
	return w.App.store.DeleteEntry(collection, path)
}

// Search finds the requests of a collection that match a query.
func (w Workspace) Search(collection, query string) ([]model.TreeNode, error) {
	return w.App.store.Search(collection, query)
}

// Requests service: the requests of a collection.
type Requests struct{ App *App }

// Load reads a request.
func (r Requests) Load(collection, path string) (model.Request, error) {
	return r.App.store.LoadRequest(collection, path)
}

// Save writes a request.
func (r Requests) Save(collection, path string, req model.Request) error {
	if path == "" {
		return errors.New("这个请求还没有保存路径")
	}
	if req.Name == "" {
		req.Name = strings.TrimSuffix(filepath.Base(path), ".json")
	}
	return r.App.store.SaveRequest(collection, path, req)
}

// New creates an empty request in a folder of a collection.
func (r Requests) New(collection, folder, name string) (model.Request, error) {
	req := model.Request{
		Name:    name,
		Method:  "GET",
		URL:     "",
		Headers: model.DefaultHeaders(),
		Body:    model.Body{Type: model.BodyNone},
		Auth:    model.Auth{Type: model.AuthNone},
	}
	path := name + ".json"
	if folder != "" {
		path = filepath.Join(folder, name+".json")
	}
	if err := r.App.store.SaveRequest(collection, path, req); err != nil {
		return req, err
	}
	return r.App.store.LoadRequest(collection, path)
}

// Reorder writes the order of the entries of a folder of a collection:
// the names are the ones on disk, and the folder is the one in the
// collection, empty for its root.
func (r Requests) Reorder(collection, folder string, names []string) error {
	return r.App.store.SaveOrder(collection, folder, names)
}

// SortByTime forgets the order of a folder, so what is in it shows by
// the time it was added again.
func (r Requests) SortByTime(collection, folder string) error {
	return r.App.store.ClearOrder(collection, folder)
}

// Environments service: the variables and the secrets.
type Environments struct{ App *App }

// List returns every environment.
func (e Environments) List() []model.Environment { return e.App.store.ListEnvironments() }

// Load reads one environment.
func (e Environments) Load(name string) (model.Environment, error) {
	return e.App.store.LoadEnvironment(name)
}

// Save writes an environment.
func (e Environments) Save(env model.Environment) error {
	return e.App.store.SaveEnvironment(env)
}

// Delete removes an environment.
func (e Environments) Delete(name string) error {
	if err := e.App.store.DeleteEnvironment(name); err != nil {
		return err
	}
	// The environment that was in use is gone: none is in use now.
	if e.Current() == name {
		_ = e.Use("")
	}
	return nil
}

// Rename gives an environment another name: its file is written under the
// new name, with its variables and its secrets, and the old one is gone.
// The environment in use keeps being in use, under its new name.
func (e Environments) Rename(old, name string) error {
	env, err := e.App.store.LoadEnvironment(old)
	if err != nil {
		return err
	}
	env.Name = name
	if err := e.App.store.SaveEnvironment(env); err != nil {
		return err
	}
	// The secrets go with the environment.
	secrets := e.App.store.LoadSecrets(old)
	if len(secrets) > 0 {
		if err := e.App.store.SaveSecrets(name, secrets); err != nil {
			return err
		}
	}
	if err := e.App.store.DeleteEnvironment(old); err != nil {
		return err
	}
	if e.Current() == old {
		_ = e.Use(name)
	}
	return nil
}

// Current returns the name of the environment in use.
func (e Environments) Current() string {
	e.App.mu.RLock()
	defer e.App.mu.RUnlock()
	return e.App.env
}

// Use selects the environment in use.
func (e Environments) Use(name string) error {
	e.App.mu.Lock()
	e.App.env = name
	e.App.mu.Unlock()
	// The environment in use is kept in the workspace: the app comes
	// back with the same variables in use.
	if e.App.store.Root() == "" {
		return nil
	}
	cfg := e.App.store.LoadConfig()
	cfg.Env = name
	return e.App.store.SaveConfig(cfg)
}

// SetSecret stores a secret of an environment. The value never goes into the
// environment file, so it stays out of git.
func (e Environments) SetSecret(env, name, value string) error {
	secrets := e.App.store.LoadSecrets(env)
	secrets[name] = value
	return e.App.store.SaveSecrets(env, secrets)
}

// Secrets returns the secrets of an environment, with their values hidden.
func (e Environments) Secrets(env string) map[string]string {
	secrets := e.App.store.LoadSecrets(env)
	out := map[string]string{}
	for k := range secrets {
		out[k] = "••••••"
	}
	return out
}

// SecretNames returns the names of the secrets of an environment.
func (e Environments) SecretNames(env string) []string {
	secrets := e.App.store.LoadSecrets(env)
	out := make([]string, 0, len(secrets))
	for k := range secrets {
		out = append(out, k)
	}
	return out
}

// DeleteSecret removes a secret.
func (e Environments) DeleteSecret(env, name string) error {
	secrets := e.App.store.LoadSecrets(env)
	delete(secrets, name)
	return e.App.store.SaveSecrets(env, secrets)
}

// scope builds the variable scope of the app for an environment.
func (a *App) scope(envName string) vars.Scope {
	a.mu.RLock()
	defer a.mu.RUnlock()
	scope := vars.Scope{
		Global:      map[string]string{},
		Collection:  map[string]string{},
		Environment: map[string]string{},
		Runtime:     map[string]string{},
	}
	for k, v := range a.collection {
		scope.Collection[k] = v
	}
	for k, v := range a.runtime {
		scope.Runtime[k] = v
	}
	if envName != "" {
		if env, err := a.store.LoadEnvironment(envName); err == nil {
			for k, v := range env.Variables {
				scope.Environment[k] = v
			}
		}
		for k, v := range a.store.LoadSecrets(envName) {
			scope.Environment[k] = v
		}
	}
	return scope
}

// Scope returns the variables in use.
func (a *App) Scope() vars.Scope { return a.scope(a.currentEnv()) }

func (a *App) currentEnv() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.env
}

// loadEnv takes the environment the last session had in use: the
// workspace keeps it, so the requests keep the same variables.
func (a *App) loadEnv() {
	if a.store.Root() == "" {
		return
	}
	name := a.store.LoadConfig().Env
	if name == "" {
		return
	}
	// An environment that is gone is not put in use.
	if _, err := a.store.LoadEnvironment(name); err != nil {
		return
	}
	a.mu.Lock()
	a.env = name
	a.mu.Unlock()
}

// undefinedMessage says which variables are not defined, and where
// they would come from: the environment in use, or nowhere at all.
func (a *App) undefinedMessage(names []string) string {
	where := "现在没有用环境"
	if env := a.currentEnv(); env != "" {
		where = "环境「" + env + "」里没有"
	}
	return "变量 " + strings.Join(names, "、") + " 没有定义（" + where + "）"
}

// SetRuntimeVariable sets a variable for the running requests.
func (a *App) SetRuntimeVariable(name, value string) {
	a.mu.Lock()
	a.runtime[name] = value
	a.mu.Unlock()
}

// resolveText resolves the variables of a text with the scope in use.
func (a *App) resolveText(text string) string {
	out, _ := a.scope(a.currentEnv()).Resolve(text)
	return out
}

// ctxScope returns the scope of a context, keeping the call alive.
func ctxScope(ctx context.Context, a *App) vars.Scope {
	select {
	case <-ctx.Done():
		return vars.Scope{}
	default:
	}
	return a.Scope()
}
