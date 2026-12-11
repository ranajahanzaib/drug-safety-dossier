package main

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestHistoricalLabelZipExtractsDocumentWithoutFilesystemWrites(t *testing.T) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	file, err := writer.Create("spl.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = file.Write([]byte(`<?xml version="1.0"?><document xmlns="urn:hl7-org:v3"><title>Example</title></document>`)); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := extractSPLXML(buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte("<document")) {
		t.Fatal("extracted payload is not SPL document XML")
	}
}

func TestHistoricalLabelZipRejectsTraversalAndInvalidSetIDs(t *testing.T) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	file, err := writer.Create("../../outside.xml")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.Write([]byte(`<document/>`))
	_ = writer.Close()
	if _, err = extractSPLXML(buffer.Bytes()); err == nil {
		t.Fatal("path traversal entry accepted")
	}
	if setIDPattern.MatchString("../../secrets") {
		t.Fatal("invalid set id accepted")
	}
	if !setIDPattern.MatchString("021831ab-dfeb-40fc-aede-4aa1fbb8d918") {
		t.Fatal("valid DailyMed set id rejected")
	}
}
