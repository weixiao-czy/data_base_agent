package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestReadPDFFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "论文.PDF")
	const original = "%PDF-1.7\n%%EOF"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := readPDFFile(path)
	if err != nil || file.Name != "论文.PDF" || file.Data != base64.StdEncoding.EncodeToString([]byte(original)) {
		t.Fatalf("unexpected PDF payload: %v %v", file, err)
	}
	if err := os.Truncate(path, (32<<20)+1); err != nil {
		t.Fatal(err)
	}
	if _, err := readPDFFile(path); err == nil {
		t.Fatal("accepted an oversized PDF")
	}
	for name, content := range map[string]string{"empty.pdf": "", "fake.pdf": "invalid", "other.txt": original} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readPDFFile(path); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestSavePDFCopy(t *testing.T) {
	for _, data := range []string{"invalid", base64.StdEncoding.EncodeToString([]byte("not a PDF"))} {
		if _, err := decodePDF(data); err == nil {
			t.Fatal("accepted invalid data")
		}
	}
	data, err := decodePDF(base64.StdEncoding.EncodeToString([]byte("%PDF-1.7\n%%EOF")))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "批注.pdf")
	if err := writePDFCopy(path, data); err != nil {
		t.Fatal(err)
	}
	if err := writePDFCopy(path, []byte("changed")); err == nil {
		t.Fatal("overwrote existing file")
	}
	saved, err := os.ReadFile(path)
	if err != nil || string(saved) != string(data) {
		t.Fatal("original changed")
	}
}

func TestDirectQueryAndPendingEdits(t *testing.T) {
	a := testApp(t)
	if got := a.DirectQuery("我想研究多头注意力机制", ""); got != "multi-head attention" {
		t.Fatal(got)
	}
	a.SetPDFDirty(true)
	if err := a.RunUpdate(); err == nil || err.Error() != "请先另存 PDF 批注或关闭文件，再重启更新" {
		t.Fatal(err)
	}
}
