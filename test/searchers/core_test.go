package test

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"string-finder/internal/core"
	"strings"
	"testing"
)

func readOutputFile(t *testing.T, path, rootDir string) []string {
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open output file: %v\n", err)
	}
	defer f.Close()

	var results []string
	sc := bufio.NewScanner(f)
	first := true
	for sc.Scan() {
		if first {
			first = false
			continue
		}

		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}

		rel, err := filepath.Rel(rootDir, line)
		if err != nil {
			t.Fatalf("failed to make relative path: %v\n", err)
		}

		results = append(results, filepath.ToSlash(rel))
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("failed to read output file: %v\n", err)
	}

	return results
}

func TestSearchAllFormats(t *testing.T) {
	curDir, err := os.Getwd()
	if err != nil {
		t.Fatal("failed to get cwd: &w\n", err)
	}
	rootDir := filepath.Join(curDir, "data")

	err = core.Search(rootDir, "Греция")
	if err != nil {
		t.Fatalf("Search failed: %v\n", err)
	}

	got := readOutputFile(t, "output.txt", curDir)

	want := []string{
		"data/7z/test.7z/zip/doc/test.doc",
		"data/7z/test.7z/zip/docx/test.docx",
		"data/7z/test.7z/zip/pdf/test.pdf",
		"data/7z/test.7z/zip/ppt/test.ppt",
		"data/7z/test.7z/zip/pptx/test.pptx",
		"data/7z/test.7z/zip/txt/test.rtf",
		"data/7z/test.7z/zip/txt/test.txt",
		"data/7z/test.7z/zip/xls/test.xls",
		"data/7z/test.7z/zip/xlsx/test.xlsx",
		"data/doc/test.doc",
		"data/docx/test.docx",
		"data/pdf/test.pdf",
		"data/ppt/test.ppt",
		"data/pptx/test.pptx",
		"data/rar/test.rar/zip/doc/test.doc",
		"data/rar/test.rar/zip/docx/test.docx",
		"data/rar/test.rar/zip/pdf/test.pdf",
		"data/rar/test.rar/zip/ppt/test.ppt",
		"data/rar/test.rar/zip/pptx/test.pptx",
		"data/rar/test.rar/zip/txt/test.rtf",
		"data/rar/test.rar/zip/txt/test.txt",
		"data/rar/test.rar/zip/xls/test.xls",
		"data/rar/test.rar/zip/xlsx/test.xlsx",
		"data/txt/test.rtf",
		"data/txt/test.txt",
		"data/xls/test.xls",
		"data/xlsx/test.xlsx",
		"data/zip/test.zip/zip/doc/test.doc",
		"data/zip/test.zip/zip/docx/test.docx",
		"data/zip/test.zip/zip/pdf/test.pdf",
		"data/zip/test.zip/zip/ppt/test.ppt",
		"data/zip/test.zip/zip/pptx/test.pptx",
		"data/zip/test.zip/zip/txt/test.rtf",
		"data/zip/test.zip/zip/txt/test.txt",
		"data/zip/test.zip/zip/xls/test.xls",
		"data/zip/test.zip/zip/xlsx/test.xlsx",
	}

	sort.Strings(got)
	sort.Strings(want)

	if len(got) != len(want) {
		t.Fatalf("expected %d results, got %d\n", len(want), len(got))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("mismatch at %d: \n got: %s\n want: %s \n", i, got[i], want[i])
		}
	}
}
