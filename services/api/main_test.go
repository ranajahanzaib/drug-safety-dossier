package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"pharmalens/internal/storage"
)

func TestCatalogContainsFiftyConfiguredConcepts(t *testing.T) {
	if err := json.Unmarshal(mustRead(t, "../../datasets/drug-catalog/catalog.json"), &catalog); err != nil {
		t.Fatal(err)
	}
	if got := len(catalog); got != 50 {
		t.Fatalf("catalog has %d entries, want 50", got)
	}
	seen := map[string]bool{}
	for _, d := range catalog {
		if seen[d.Name] {
			t.Errorf("duplicate catalog ingredient %q", d.Name)
		}
		seen[d.Name] = true
	}
}

func TestListDrugsFiltersConfiguredCatalog(t *testing.T) {
	if err := json.Unmarshal(mustRead(t, "../../datasets/drug-catalog/catalog.json"), &catalog); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/api/drugs?q=lisino", nil)
	w := httptest.NewRecorder()
	listDrugs(w, r)
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	var got []Drug
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "Lisinopril" {
		t.Fatalf("unexpected results: %#v", got)
	}
}

func TestSourceSnapshotServesStaleLastGoodPayload(t *testing.T) {
	old := snapshotStore
	store, err := storage.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	snapshotStore = store
	t.Cleanup(func() { snapshotStore = old })
	source := Source{Source: "openFDA Drug Label", URL: "https://api.fda.gov/drug/label.json?search=test"}
	payload := []byte(`{"meta":{"last_updated":"2026-12-01"},"results":[{"effective_time":"20261201"}]}`)
	first := saveSnapshot(source, "test-key", source.Source, payload, 200, "available", int64Pointer(1), "2026-12-01")
	if first.Status != "available" || first.SnapshotID == "" {
		t.Fatalf("unexpected first snapshot: %#v", first)
	}
	stale := fallbackSnapshot(source, "test-key", "upstream offline")
	if !stale.Stale || stale.Status != "stale" || stale.Error != "upstream offline" {
		t.Fatalf("unexpected stale state: %#v", stale)
	}
	if stale.SnapshotID != first.SnapshotID || !json.Valid(stale.Data) {
		t.Fatal("last verified payload was not recovered")
	}
}

func int64Pointer(n int64) *int64 { return &n }

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
