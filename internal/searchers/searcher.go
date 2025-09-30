package searchers

func SearchInFile(ext string, data []byte, query string) (bool, error) {
	switch ext {
	case ".docx":
		return SearchInDocx(data, query)
	case ".doc":
		return SearchInDoc(data, query)
	case ".pptx":
		return SearchInPptx(data, query)
	case ".ppt":
		return SearchInPpt(data, query)
	case ".xlsx":
		return SearchInXlsx(data, query)
	case ".xls":
		return SearchInXls(data, query)
	case ".rtf", ".txt", ".html", ".htm", ".json", ".md", ".xml", ".csv", ".log":
		return SearchInTextFile(data, query, ext)
	case ".pdf":
		return SearchInPdf(data, query)
	}
	return false, nil
}