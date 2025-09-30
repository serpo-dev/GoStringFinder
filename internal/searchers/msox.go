package searchers

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"

	"string-finder/internal/helpers"
)

func extractFromZipSingle(data []byte, filePath, searchQuery string) (bool, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false, err
	}

	var documentFile *zip.File
	for _, file := range reader.File {
		if file.Name == filePath {
			documentFile = file
			break
		}
	}
	if documentFile == nil {
		return false, nil
	}

	fileReader, err := documentFile.Open()
	if err != nil {
		return false, err
	}
	defer fileReader.Close()

	content, err := io.ReadAll(fileReader)
	if err != nil {
		return false, nil
	}

	text, err := helpers.ExtractTextFromXML(content)
	if err != nil {
		return false, err
	}

	contains := strings.Contains(text, searchQuery)

	return contains, nil
}

func extractFromZipMultiple(data []byte, prefix, searchQuery string) (bool, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false, err
	}

	var foundAnySlide bool
	var allText strings.Builder

	for _, file := range reader.File {
		if strings.HasPrefix(strings.ToLower(file.Name), prefix) && strings.HasSuffix(strings.ToLower(file.Name), ".xml") {
			foundAnySlide = true

			fileReader, err := file.Open()
			if err != nil {
				return false, err
			}
			defer fileReader.Close()

			content, err := io.ReadAll(fileReader)
			if err != nil {
				return false, nil
			}

			text, err := helpers.ExtractTextFromXML(content)
			if err != nil {
				return false, err
			}

			allText.WriteString(text)
			allText.WriteString("\n")
		}
	}

	if !foundAnySlide {
		return false, nil
	}

	contains := strings.Contains(allText.String(), searchQuery)

	return contains, nil
}

func SearchInDocx(data []byte, searchQuery string) (bool, error) {
	return extractFromZipSingle(data, "word/document.xml", searchQuery)
}

func SearchInPptx(data []byte, searchQuery string) (bool, error) {
	return extractFromZipMultiple(data, "ppt/slides/", searchQuery)
}

func SearchInXlsx(data []byte, searchQuery string) (bool, error) {
	return extractFromZipSingle(data, "xl/sharedStrings.xml", searchQuery)
}
