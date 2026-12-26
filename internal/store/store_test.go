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
