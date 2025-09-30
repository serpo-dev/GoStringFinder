package test

import (
	"string-finder/internal/helpers"
	"testing"
)

func TestIsSupported(t *testing.T) {
	supported := []string{".doc", ".docx", ".ppt", ".pptx", ".xls", ".xlsx", ".rtf", ".txt", ".html", ".htm", ".json", ".md", ".xml", ".csv", ".log", ".pdf"}
	for _, ext := range supported {
		if !helpers.IsSupported(ext) {
			t.Errorf("expected %s to be supported\n", ext)
		}
	}

	unsupported := []string{".exe", ".ddl", ".bin", ".jpg", ".png"}
	for _, ext := range unsupported {
		if helpers.IsSupported(ext) {
			t.Errorf("expected %s to be unsupported\n", ext)
		}
	}
}

func TestIsArchive(t *testing.T) {
	archives := []string{".zip", ".rar", ".7z"}
	for _, ext := range archives {
		if !helpers.IsArchive(ext) {
			t.Errorf("expected %s to be archive\n", ext)
		}
	}

	notArchives := []string{".doc", ".txt", ".pdf"}
	for _, ext := range notArchives {
		if helpers.IsArchive(ext) {
			t.Errorf("expected %s not to be archive\n", ext)
		}
	}
}
