// Package store reads and writes everything MoWen keeps on disk. The layout
// is plain JSON files so a workspace can live in git and stay readable.
package store

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"mowen/internal/model"
)

//go:embed seed
var seedFS embed.FS

// Store is a workspace on disk.
type Store struct {
	mu   sync.RWMutex
	root string
}

// New returns a store rooted at the given directory.
func New(root string) *Store { return &Store{root: root} }

// Root returns the workspace directory.
func (s *Store) Root() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.root
}

// Open points the store at another workspace directory.
func (s *Store) Open(root string) error {
	if root == "" {
		return errors.New("没有指定工作区")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	s.mu.Lock()
	s.root = root
	s.mu.Unlock()
	return s.ensureLayout()
}

func (s *Store) ensureLayout() error {
	root := s.Root()
	for _, dir := range []string{"collections", "environments", "docs", ".mowen"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) path(parts ...string) string {
	return filepath.Join(append([]string{s.Root()}, parts...)...)
}

// ---------------------------------------------------------------- config

// LoadConfig reads mowen.config.json, returning defaults when it is missing.
func (s *Store) LoadConfig() model.Config {
	cfg := model.Config{AI: model.AICfg{Provider: "openai", BaseURL: "https://api.openai.com/v1", Model: "gpt-4o-mini"}, Redact: true}
	data, err := os.ReadFile(s.path("mowen.config.json"))
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg)
	if cfg.AI.Provider == "" {
		cfg.AI.Provider = "openai"
	}
	return cfg
}

// SaveConfig writes mowen.config.json.
func (s *Store) SaveConfig(cfg model.Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path("mowen.config.json"), append(data, '\n'), 0o644)
}

// ----------------------------------------------------------- collections

// CollectionMeta is the collection.json file.
type CollectionMeta struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Items       []Item `json:"items,omitempty"`
}

// Item is one ordered entry of a collection.
type Item struct {
	Type string `json:"type"` // folder or request
	Name string `json:"name"`
}

// orderFile is the file that holds the order of the entries of a folder.
// Every folder of a collection has one: the root of a collection as
// well as the folders in it, so that one rule keeps them all.
const orderFile = ".mowen-order.json"

// ListCollections returns the names of every collection, sorted.
func (s *Store) ListCollections() []string {
	entries, err := os.ReadDir(s.path("collections"))
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

func (s *Store) collectionDir(collection string) string {
	return s.path("collections", collection)
}

// LoadCollection reads the metadata of a collection.
func (s *Store) LoadCollection(collection string) (CollectionMeta, error) {
	meta := CollectionMeta{Name: collection}
	data, err := os.ReadFile(filepath.Join(s.collectionDir(collection), "collection.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return meta, nil
		}
		return meta, err
	}
	_ = json.Unmarshal(data, &meta)
	if meta.Name == "" {
		meta.Name = collection
	}
	return meta, nil
}

// SaveCollection writes the metadata of a collection.
func (s *Store) SaveCollection(collection string, meta CollectionMeta) error {
	if meta.Name == "" {
		meta.Name = collection
	}
	dir := s.collectionDir(collection)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// The order of the entries is kept in the order file of the
	// folder, so that what a person reads here is only what the
	// collection is.
	meta.Items = nil
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "collection.json"), append(data, '\n'), 0o644)
}

// CreateCollection makes a new collection directory.
func (s *Store) CreateCollection(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("集合需要名字")
	}
	dir := s.collectionDir(name)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("集合 %q 已经存在", name)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return s.SaveCollection(name, CollectionMeta{Name: name})
}

// DeleteCollection removes a collection and everything in it.
func (s *Store) DeleteCollection(name string) error {
	return os.RemoveAll(s.collectionDir(name))
}

// TreeAll returns the tree of the whole workspace: every collection is
// a root of it, and what is in a collection hangs under it.
func (s *Store) TreeAll() ([]model.TreeNode, error) {
	var out []model.TreeNode
	for _, name := range s.ListCollections() {
		order, _ := s.orderNames(name, "")
		sub, err := s.walk(s.collectionDir(name), "", order, name)
		if err != nil {
			continue
		}
		out = append(out, model.TreeNode{
			Name:       name,
			Type:       model.NodeCollection,
			Path:       name,
			Collection: name,
			Children:   sub,
		})
	}
	return out, nil
}

// Tree returns the folder and request tree of a collection.
func (s *Store) Tree(collection string) ([]model.TreeNode, error) {
	dir := s.collectionDir(collection)
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("找不到集合 %q", collection)
	}
	order, _ := s.orderNames(collection, "")
	return s.walk(dir, "", order, collection)
}

// orderNames returns the order of the entries of a folder, and whether
// the folder has an order of its own. A folder without one shows what
// is in it by the time it was added.
func (s *Store) orderNames(collection, dir string) ([]string, bool) {
	full := s.collectionDir(collection)
	if dir != "" {
		full = filepath.Join(full, dir)
	}
	data, err := os.ReadFile(filepath.Join(full, orderFile))
	if err != nil {
		return nil, false
	}
	var names []string
	if err := json.Unmarshal(data, &names); err != nil {
		return nil, false
	}
	return names, true
}

// SaveOrder writes the order of the entries of a folder of a collection.
// The names are the ones on disk: a request with its .json, a folder
// without.
func (s *Store) SaveOrder(collection, dir string, names []string) error {
	full := s.collectionDir(collection)
	if dir != "" {
		full = filepath.Join(full, dir)
	}
	if err := os.MkdirAll(full, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(names, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(full, orderFile), append(data, '\n'), 0o644)
}

// ClearOrder forgets the order of a folder, so what is in it shows by
// the time it was added again.
func (s *Store) ClearOrder(collection, dir string) error {
	full := s.collectionDir(collection)
	if dir != "" {
		full = filepath.Join(full, dir)
	}
	err := os.Remove(filepath.Join(full, orderFile))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// insertOrder puts a new entry at the end of the order of its folder, so
// the entries keep the order they were added in. A folder with no order
// of its own keeps none: its entries show by the time they were added.
func (s *Store) insertOrder(collection, dir, name string) {
	names, ok := s.orderNames(collection, dir)
	if !ok {
		return
	}
	out := make([]string, 0, len(names)+1)
	for _, n := range names {
		if n != name {
			out = append(out, n)
		}
	}
	out = append(out, name)
	_ = s.SaveOrder(collection, dir, out)
}

// entryKey is how an entry of a folder sorts: the folders come first,
// then the requests by the time they were added, the first one added
// first.
func (s *Store) entryKey(collection, rel, name string) (bool, string) {
	if !strings.HasSuffix(name, ".json") {
		return true, ""
	}
	child := name
	if rel != "" {
		child = filepath.Join(rel, name)
	}
	req, err := s.LoadRequest(collection, child)
	if err != nil {
		return false, ""
	}
	// The ID of a request is the time it was made, so it tells one
	// request from another even when they were made in the same second.
	key := req.ID
	if key == "" {
		key = req.CreatedAt
	}
	return false, key
}

func (s *Store) walk(dir, rel string, order []string, collection string) ([]model.TreeNode, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	byName := map[string]os.DirEntry{}
	for _, e := range entries {
		if e.Name() == "collection.json" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		byName[e.Name()] = e
	}
	used := map[string]bool{}
	var nodes []model.TreeNode
	appendNode := func(name string, e os.DirEntry) {
		used[name] = true
		childRel := name
		if rel != "" {
			childRel = filepath.Join(rel, name)
		}
		if e.IsDir() {
			subOrder, _ := s.orderNames(collection, childRel)
			sub, _ := s.walk(filepath.Join(dir, name), childRel, subOrder, collection)
			nodes = append(nodes, model.TreeNode{Name: name, Type: model.NodeFolder, Path: childRel, Collection: collection, Children: sub})
			return
		}
		if !strings.HasSuffix(name, ".json") {
			return
		}
		req, err := s.LoadRequest(collection, childRel)
		method := ""
		if err == nil {
			method = req.Method
		}
		nodes = append(nodes, model.TreeNode{Name: strings.TrimSuffix(name, ".json"), Type: model.NodeRequest, Path: childRel, Collection: collection, Method: method})
	}
	// What has a place of its own comes first: the order the user
	// gave it, by dragging it there.
	for _, item := range order {
		if e, ok := byName[item]; ok {
			appendNode(item, e)
			continue
		}
		// The order of a collection keeps the name without its .json.
		if e, ok := byName[item+".json"]; ok {
			appendNode(item+".json", e)
		}
	}
	// What is left has no place of its own: it shows by the time it
	// was added, the first one added first.
	var rest []string
	for name := range byName {
		if !used[name] {
			rest = append(rest, name)
		}
	}
	sort.Slice(rest, func(i, j int) bool {
		fi, ki := s.entryKey(collection, rel, rest[i])
		fj, kj := s.entryKey(collection, rel, rest[j])
		if fi != fj {
			return fi
		}
		if fi {
			return rest[i] < rest[j]
		}
		return ki < kj
	})
	for _, name := range rest {
		appendNode(name, byName[name])
	}
	return nodes, nil
}

// SaveRequest writes a request file, relative to the collection directory.
func (s *Store) SaveRequest(collection, rel string, req model.Request) error {
	dir := s.collectionDir(collection)
	full := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	if req.ID == "" {
		req.ID = newID()
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if req.CreatedAt == "" {
		req.CreatedAt = now
		// A request that is new goes to the end of the order of the
		// folder it is in, so that the folder keeps the order the
		// requests were added in.
		dir := filepath.Dir(rel)
		if dir == "." {
			dir = ""
		}
		s.insertOrder(collection, dir, filepath.Base(rel))
	}
	req.UpdatedAt = now
	data, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(full, append(data, '\n'), 0o644)
}

// LoadRequest reads a request file, relative to the collection directory.
func (s *Store) LoadRequest(collection, rel string) (model.Request, error) {
	var req model.Request
	data, err := os.ReadFile(filepath.Join(s.collectionDir(collection), rel))
	if err != nil {
		return req, err
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return req, err
	}
	if req.Body.Type == "" {
		req.Body.Type = model.BodyNone
	}
	if req.Auth.Type == "" {
		req.Auth.Type = model.AuthNone
	}
	return req, nil
}

// DeleteEntry removes a request file or a folder of a collection.
func (s *Store) DeleteEntry(collection, rel string) error {
	return os.RemoveAll(filepath.Join(s.collectionDir(collection), rel))
}

// RenameEntry moves a request file or a folder inside a collection.
func (s *Store) RenameEntry(collection, rel, newName string) (string, error) {
	oldPath := filepath.Join(s.collectionDir(collection), rel)
	if _, err := os.Stat(oldPath); err != nil {
		return "", err
	}
	newPath := filepath.Join(filepath.Dir(oldPath), newName)
	if _, err := os.Stat(newPath); err == nil {
		return "", fmt.Errorf("%s 已经存在", newName)
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(rel), newName), nil
}

// MoveEntry moves a request file or a folder to another folder of the
// collection, and returns its new relative path.
func (s *Store) MoveEntry(collection, rel, targetDir string) (string, error) {
	src := filepath.Join(s.collectionDir(collection), rel)
	if _, err := os.Stat(src); err != nil {
		return "", err
	}
	dstDir := filepath.Join(s.collectionDir(collection), targetDir)
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dstDir, filepath.Base(rel))
	if _, err := os.Stat(dst); err == nil {
		return "", fmt.Errorf("%s 在 %s 里已经存在", filepath.Base(rel), targetDir)
	}
	if err := os.Rename(src, dst); err != nil {
		return "", err
	}
	return filepath.Join(targetDir, filepath.Base(rel)), nil
}

// CopyEntry copies a request or a folder into a folder of the collection and
// returns the path of the copy.
func (s *Store) CopyEntry(collection, rel, targetDir string) (string, error) {
	src := filepath.Join(s.collectionDir(collection), rel)
	info, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	dstDir := filepath.Join(s.collectionDir(collection), targetDir)
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return "", err
	}
	base := filepath.Base(rel)
	dst := filepath.Join(dstDir, base)
	if _, err := os.Stat(dst); err == nil {
		ext := filepath.Ext(base)
		stem := strings.TrimSuffix(base, ext)
		for i := 2; ; i++ {
			dst = filepath.Join(dstDir, fmt.Sprintf("%s %d%s", stem, i, ext))
			if _, err := os.Stat(dst); err != nil {
				break
			}
		}
	}
	if info.IsDir() {
		if err := copyTree(src, dst); err != nil {
			return "", err
		}
	} else if err := copyFile(src, dst); err != nil {
		return "", err
	}
	return filepath.Join(targetDir, filepath.Base(dst)), nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return copyFile(path, target)
	})
}

// CreateFolder makes a folder inside a collection.
func (s *Store) CreateFolder(collection, parent, name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", errors.New("文件夹需要名字")
	}
	dir := filepath.Join(s.collectionDir(collection), parent, name)
	if _, err := os.Stat(dir); err == nil {
		return "", fmt.Errorf("文件夹 %q 已经存在", name)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if parent == "" {
		return name, nil
	}
	return filepath.Join(parent, name), nil
}

// Search finds requests of a collection whose name or URL matches query.
func (s *Store) Search(collection, query string) ([]model.TreeNode, error) {
	tree, err := s.Tree(collection)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	var out []model.TreeNode
	var walk func(nodes []model.TreeNode)
	walk = func(nodes []model.TreeNode) {
		for _, n := range nodes {
			if n.Type == model.NodeRequest {
				req, err := s.LoadRequest(collection, n.Path)
				if err != nil {
					continue
				}
				hit := strings.Contains(strings.ToLower(req.Name), q) ||
					strings.Contains(strings.ToLower(req.URL), q) ||
					strings.Contains(strings.ToLower(req.Method), q)
				if hit {
					out = append(out, n)
				}
				continue
			}
			walk(n.Children)
		}
	}
	walk(tree)
	return out, nil
}

// ---------------------------------------------------------- environments

// ListEnvironments returns every environment, sorted by name.
func (s *Store) ListEnvironments() []model.Environment {
	entries, err := os.ReadDir(s.path("environments"))
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || strings.HasSuffix(e.Name(), ".secrets.json") {
			continue
		}
		names = append(names, strings.TrimSuffix(e.Name(), ".json"))
	}
	sort.Strings(names)
	var out []model.Environment
	for _, n := range names {
		env, err := s.LoadEnvironment(n)
		if err == nil {
			out = append(out, env)
		}
	}
	return out
}

// LoadEnvironment reads one environment file.
func (s *Store) LoadEnvironment(name string) (model.Environment, error) {
	env := model.Environment{Name: name, Variables: map[string]string{}}
	data, err := os.ReadFile(s.path("environments", name+".json"))
	if err != nil {
		return env, err
	}
	if err := json.Unmarshal(data, &env); err != nil {
		return env, err
	}
	env.Name = name
	if env.Variables == nil {
		env.Variables = map[string]string{}
	}
	return env, nil
}

// SaveEnvironment writes an environment file.
func (s *Store) SaveEnvironment(env model.Environment) error {
	if env.Variables == nil {
		env.Variables = map[string]string{}
	}
	env.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path("environments", env.Name+".json"), append(data, '\n'), 0o644)
}

// DeleteEnvironment removes an environment and its secrets.
func (s *Store) DeleteEnvironment(name string) error {
	if err := os.Remove(s.path("environments", name+".json")); err != nil && !os.IsNotExist(err) {
		return err
	}
	// An environment without secrets has no secrets file, and that is
	// nothing to complain about.
	if err := os.Remove(s.path("environments", name+".secrets.json")); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// LoadSecrets reads the secrets of an environment. They live in their own
// file so a workspace can keep them out of git.
func (s *Store) LoadSecrets(name string) map[string]string {
	out := map[string]string{}
	data, err := os.ReadFile(s.path("environments", name+".secrets.json"))
	if err != nil {
		return out
	}
	_ = json.Unmarshal(data, &out)
	return out
}

// SaveSecrets writes the secrets of an environment.
func (s *Store) SaveSecrets(name string, secrets map[string]string) error {
	if secrets == nil {
		secrets = map[string]string{}
	}
	data, err := json.MarshalIndent(secrets, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path("environments", name+".secrets.json"), append(data, '\n'), 0o600)
}

// -------------------------------------------------------------- history

// History reads the request history, newest first.
func (s *Store) History() []model.HistoryItem {
	data, err := os.ReadFile(s.path(".mowen", "history.json"))
	if err != nil {
		return nil
	}
	var items []model.HistoryItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil
	}
	return items
}

// AppendHistory adds one entry to the history, keeping the last 200.
func (s *Store) AppendHistory(item model.HistoryItem) {
	items := s.History()
	items = append([]model.HistoryItem{item}, items...)
	if len(items) > 200 {
		items = items[:200]
	}
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(s.path(".mowen", "history.json"), append(data, '\n'), 0o644)
}

// ClearHistory empties the history.
func (s *Store) ClearHistory() error {
	return os.Remove(s.path(".mowen", "history.json"))
}

// ----------------------------------------------------------------- docs

// DocsDir is the directory AI documentation is written to.
func (s *Store) DocsDir() string { return s.path("docs") }

// Seed writes the sample collection and environment into a workspace that
// has none yet. It is only called when the user asks for the sample: a
// workspace is empty because the user has not made anything in it yet.
func (s *Store) Seed() error {
	if len(s.ListCollections()) > 0 {
		return nil
	}
	if err := s.copySeed("seed/示例", filepath.Join("collections", "示例")); err != nil {
		return err
	}
	env := model.Environment{Name: "demo", Variables: map[string]string{
		"baseUrl": "https://jsonplaceholder.typicode.com",
	}}
	return s.SaveEnvironment(env)
}

func (s *Store) copySeed(from, to string) error {
	base := s.path(to)
	return fs.WalkDir(seedFS, from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(base, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := seedFS.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

func newID() string {
	return time.Now().UTC().Format("20060102150405.000000000")
}
