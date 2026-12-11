package labels

import (
	"strings"
	"testing"
)

func TestParseSectionsAndNormalizeMarkupText(t *testing.T) {
	xml := `<document xmlns="urn:hl7-org:v3"><component><structuredBody><component><section><code code="43685-7" displayName="WARNINGS AND PRECAUTIONS SECTION"/><title>5 WARNINGS AND PRECAUTIONS</title><text><paragraph>Monitor <content>renal function</content>.</paragraph></text></section></component></structuredBody></component></document>`
	sections, err := Parse(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 {
		t.Fatalf("got %d sections", len(sections))
	}
	if sections[0].Normalized != "Monitor renal function." {
		t.Fatalf("unexpected normalized text %q", sections[0].Normalized)
	}
}

func TestCompareProducesStableChangesAndPriority(t *testing.T) {
	before := []Section{{Code: "a", Name: "BOXED WARNING SECTION", Title: "Boxed warning", Text: "Use medicine carefully.", Normalized: "Use medicine carefully."}, {Code: "b", Name: "ADVERSE REACTIONS SECTION", Title: "Adverse reactions", Text: "Nausea.", Normalized: "Nausea."}}
	after := []Section{{Code: "a", Name: "BOXED WARNING SECTION", Title: "Boxed warning", Text: "Use this medicine carefully.", Normalized: "Use this medicine carefully."}, {Code: "c", Name: "INDICATIONS SECTION", Title: "Indications", Text: "For treatment.", Normalized: "For treatment."}}
	one := Compare(before, after)
	two := Compare(before, after)
	if len(one.Changes) != 3 || one.ChangedCount != 3 {
		t.Fatalf("unexpected result %#v", one)
	}
	if one.Changes[0].Priority != "high" {
		t.Fatalf("boxed warning priority=%s", one.Changes[0].Priority)
	}
	if one.Changes[0].Kind != "modified" {
		t.Fatalf("expected modified section, got %s", one.Changes[0].Kind)
	}
	if strings.Join(one.Changes[0].AddedWords, " ") != "this" {
		t.Fatalf("added words=%v", one.Changes[0].AddedWords)
	}
	if strings.Join(one.Changes[0].RemovedWords, " ") != "" {
		t.Fatalf("removed words=%v", one.Changes[0].RemovedWords)
	}
	if one.Changes[2].Kind != "added" {
		t.Fatalf("changes not sorted/deterministic: %#v", one.Changes)
	}
	if one.Changes[0].Code != two.Changes[0].Code {
		t.Fatal("comparison order changed between runs")
	}
}

func TestWordDiffBoundsLargeDocuments(t *testing.T) {
	removed, added, truncated := wordDiff(strings.Repeat("word ", 1501), "small change", 1500)
	if !truncated || len(removed) != 0 || len(added) != 0 {
		t.Fatal("large word diff must be bounded and explicitly marked")
	}
}
