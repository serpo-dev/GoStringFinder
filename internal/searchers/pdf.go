package searchers

import (
	"bytes"
	"strings"

	pdf "github.com/ledongthuc/pdf"
)

func SearchInPdf(data []byte, searchQuery string) (bool, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false, err
	}

	var textBuilder strings.Builder
	totalPage := r.NumPage()

	for pageIndex := 1; pageIndex <= totalPage; pageIndex++ {
		page := r.Page(pageIndex)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}
		textBuilder.WriteString(text)
	}

	contains := strings.Contains(strings.ToLower(textBuilder.String()), strings.ToLower(searchQuery))

	return contains, nil
}
