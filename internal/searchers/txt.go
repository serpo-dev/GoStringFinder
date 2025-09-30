package searchers

import (
	"bytes"
	"io"
	"strings"

	"string-finder/internal/helpers"
)

func SearchInTextFile(data []byte, query, ext string) (bool, error) {
	reader, _ := io.ReadAll(bytes.NewReader(data))
	text := string(reader)

	if strings.EqualFold(ext, ".rtf") {
		text = helpers.ExtractTextFromRTF(text)
	}

	if strings.Contains(strings.ToLower(text), strings.ToLower(query)) {
		return true, nil
	}

	return false, nil
}
