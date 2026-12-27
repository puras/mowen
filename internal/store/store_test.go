package store

import (
	"os"
	"path/filepath"
	"testing"

	"mowen/internal/model"
)

func TestSeedCreatesSampleCollection(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.Seed(); err != nil {
		t.Fatal(err)
	}
	collections := s.ListCollections()
	if len(collections) != 1 || collections[0] != "示例" {
		t.Fatalf("unexpected collections: %v", collections)
	}
	tree, err := s.Tree("示例")
	if err != nil {
		t.Fatal(err)
	}
	if len(tree) == 0 {
		t.Fatal("the sample collection is empty")
	}
	envs := s.ListEnvironments()
	if len(envs) != 1 || envs[0].Variables["baseUrl"] == "" {
		t.Fatalf("unexpected environments: %v", envs)
	}
	// A second seed changes nothing.
	if err := s.Seed(); err != nil {
		t.Fatal(err)
	}
	if len(s.ListCollections()) != 1 {
		t.Fatal("the seed ran twice")
	}
}

func TestDeleteEnvironmentWithoutSecrets(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	// An environment without secrets has no secrets file, and deleting
	// it is nothing to complain about.
	if err := s.SaveEnvironment(model.Environment{Name: "dev"}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteEnvironment("dev"); err != nil {
		t.Fatalf("deleting an environment without secrets failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "environments", "dev.json")); !os.IsNotExist(err) {
		t.Fatalf("the environment file is still there: %v", err)
	}
}

func TestSaveAndLoadRequest(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateCollection("c"); err != nil {
		t.Fatal(err)
	}
	req := model.Request{Name: "r", Method: "GET", URL: "https://example.com"}
	if err := s.SaveRequest("c", "folder/r.json", req); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.LoadRequest("c", "folder/r.json")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID == "" {
		t.Fatal("the request has no id")
	}
	if loaded.CreatedAt == "" || loaded.UpdatedAt == "" {
		t.Fatal("the request has no timestamps")
	}
	data, err := os.ReadFile(filepath.Join(dir, "collections", "c", "folder", "r.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 || data[0] != '{' {
		t.Fatal("the request file is not readable JSON")
	}
}

func TestTreeAllHoldsEveryCollection(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"甲", "乙"} {
		if err := s.CreateCollection(name); err != nil {
			t.Fatal(err)
		}
		req := model.Request{Name: "问候", Method: "GET", URL: "https://example.com"}
		if err := s.SaveRequest(name, "问候.json", req); err != nil {
			t.Fatal(err)
		}
	}

	tree, err := s.TreeAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(tree) != 2 {
		t.Fatalf("the tree has %d roots, not 2", len(tree))
	}
	for _, root := range tree {
		if root.Type != model.NodeCollection {
			t.Fatalf("%q is not a collection", root.Name)
		}
		if root.Collection != root.Name {
			t.Fatalf("the collection %q does not know itself", root.Name)
		}
		if len(root.Children) != 1 || root.Children[0].Type != model.NodeRequest {
			t.Fatalf("the collection %q holds nothing", root.Name)
		}
		if root.Children[0].Collection != root.Name {
			t.Fatalf("the request of %q does not know its collection", root.Name)
		}
	}
}

func TestRequestsShowByTheTimeTheyWereAdded(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateCollection("c"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"一", "二", "三"} {
		req := model.Request{Name: name, Method: "GET", URL: "https://example.com"}
		if err := s.SaveRequest("c", name+".json", req); err != nil {
			t.Fatal(err)
		}
	}
	tree, err := s.Tree("c")
	if err != nil {
		t.Fatal(err)
	}
	// The order they were added in is kept: the first one added is the
	// first one shown.
	want := []string{"一", "二", "三"}
	if len(tree) != len(want) {
		t.Fatalf("the collection holds %d entries, not %d", len(tree), len(want))
	}
	for i, name := range want {
		if tree[i].Name != name {
			t.Fatalf("entry %d is %q, not %q", i, tree[i].Name, name)
		}
	}
}

func TestTheOrderOfTheUserIsKept(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateCollection("c"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"一", "二", "三"} {
		req := model.Request{Name: name, Method: "GET", URL: "https://example.com"}
		if err := s.SaveRequest("c", name+".json", req); err != nil {
			t.Fatal(err)
		}
	}
	// The user drags a request to another place: the order is theirs.
	if err := s.SaveOrder("c", "", []string{"二.json", "一.json", "三.json"}); err != nil {
		t.Fatal(err)
	}
	tree, err := s.Tree("c")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"二", "一", "三"}
	for i, name := range want {
		if tree[i].Name != name {
			t.Fatalf("entry %d is %q, not %q", i, tree[i].Name, name)
		}
	}
	// A request that is new goes to the end of the order.
	req := model.Request{Name: "四", Method: "GET", URL: "https://example.com"}
	if err := s.SaveRequest("c", "四.json", req); err != nil {
		t.Fatal(err)
	}
	tree, err = s.Tree("c")
	if err != nil {
		t.Fatal(err)
	}
	if tree[len(tree)-1].Name != "四" {
		t.Fatalf("the new request is at %q, not at the end", tree[len(tree)-1].Name)
	}
}

func TestTheOrderOfAFolderIsKept(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateCollection("c"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateFolder("c", "", "f"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"一", "二"} {
		req := model.Request{Name: name, Method: "GET", URL: "https://example.com"}
		if err := s.SaveRequest("c", filepath.Join("f", name+".json"), req); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SaveOrder("c", "f", []string{"二.json", "一.json"}); err != nil {
		t.Fatal(err)
	}
	tree, err := s.Tree("c")
	if err != nil {
		t.Fatal(err)
	}
	if len(tree) != 1 || tree[0].Type != model.NodeFolder {
		t.Fatalf("the collection holds %d entries", len(tree))
	}
	children := tree[0].Children
	if len(children) != 2 || children[0].Name != "二" || children[1].Name != "一" {
		t.Fatalf("the folder holds %v", children)
	}
}

func TestClearingTheOrderGoesBackToTheTimeTheRequestsWereAdded(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateCollection("c"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"一", "二", "三"} {
		req := model.Request{Name: name, Method: "GET", URL: "https://example.com"}
		if err := s.SaveRequest("c", name+".json", req); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SaveOrder("c", "", []string{"三.json", "二.json", "一.json"}); err != nil {
		t.Fatal(err)
	}
	// The user asks for the order of the time the requests were added
	// again: the order of the user is forgotten.
	if err := s.ClearOrder("c", ""); err != nil {
		t.Fatal(err)
	}
	tree, err := s.Tree("c")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"一", "二", "三"}
	for i, name := range want {
		if tree[i].Name != name {
			t.Fatalf("entry %d is %q, not %q", i, tree[i].Name, name)
		}
	}
}

func TestSecretsStayInTheirOwnFile(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveSecrets("demo", map[string]string{"token": "s3cret"}); err != nil {
		t.Fatal(err)
	}
	if got := s.LoadSecrets("demo")["token"]; got != "s3cret" {
		t.Fatalf("unexpected secret: %q", got)
	}
	info, err := os.Stat(filepath.Join(dir, "environments", "demo.secrets.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("the secrets file is readable by others: %v", info.Mode().Perm())
	}
}
