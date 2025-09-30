package helpers

func IsArchive(ext string) bool {
	switch ext {
	case ".zip", ".7z", ".rar":
		return true
	}
	return false
}

func IsSupported(ext string) bool {
	switch ext {
	case ".docx", ".doc", ".pptx", ".ppt", ".xlsx", ".xls", ".pdf", ".rtf", ".txt", ".html", ".htm", ".json", ".md", ".xml", ".csv", ".log":
		return true
	}
	return false
}
