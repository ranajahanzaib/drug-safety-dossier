package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSnapshotsAreContentAddressedAndLatestPointerAdvances(t *testing.T) {
	store, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first := Snapshot{Key: "labels:lisinopril", Source: "openFDA label", Payload: json.RawMessage(`{"results":[1]}`), RetrievedAt: time.Now().Add(-time.Hour)}
	first, err = store.Save(first)
	if err != nil {
		t.Fatal(err)
	}
	second := Snapshot{Key: first.Key, Source: first.Source, Payload: json.RawMessage(`{"results":[2]}`)}
	second, err = store.Save(second)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID {
		t.Fatal("different payloads must have different immutable ids")
	}
	got, err := store.Latest(first.Key)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != second.ID {
		t.Fatalf("latest=%s, want %s", got.ID, second.ID)
	}
	old, err := store.ByID(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(old.Payload) != string(first.Payload) {
		t.Fatal("previous immutable payload changed")
	}
	files, _ := filepath.Glob(filepath.Join(store.root, "objects", "*.blob"))
	if len(files) != 2 {
		t.Fatalf("got %d immutable objects, want 2", len(files))
	}
}

func TestMissingAndInvalidSnapshotsAreRejected(t *testing.T) {
	store, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Latest("missing"); !os.IsNotExist(err) {
		t.Fatalf("got %v, want not-exist", err)
	}
	if _, err = store.ByID("../../secrets"); err == nil {
		t.Fatal("invalid id accepted")
	}
	if _, err = store.Save(Snapshot{Key: "bad"}); err == nil {
		t.Fatal("empty payload accepted")
	}
}
