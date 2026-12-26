package store

import (
	"testing"
)

func TestSeedFilesAreEmbedded(t *testing.T) {
	entries, err := seedFS.ReadDir("seed")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Log("seed entry:", e.Name(), e.IsDir())
	}
	if _, err := seedFS.ReadFile("seed/示例/collection.json"); err != nil {
		t.Fatal(err)
	}
}
