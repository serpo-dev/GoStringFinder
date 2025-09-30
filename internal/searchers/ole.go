package searchers

import (
	"bytes"
	"io"
	"strings"

	"github.com/richardlehane/mscfb"

	"string-finder/internal/helpers"
)

func searchInOle(data []byte, streamName, searchQuery string) (bool, error) {
	cfb, err := mscfb.New(bytes.NewReader(data))
	if err != nil {
		return false, nil
	}

	var docStream io.Reader

	for entry, err := cfb.Next(); err == nil; entry, err = cfb.Next() {
		name := strings.ToLower(entry.Name)
		if name == streamName {
			docStream = entry
			break
		}
	}

	if docStream == nil {
		return false, nil
	}

	buf := new(bytes.Buffer)
	_, err = io.Copy(buf, docStream)
	if err != nil {
		return false, err
	}

	text := helpers.ExtractUTF16(buf.Bytes())

	contains := strings.Contains(text, searchQuery)

	return contains, err
}

func SearchInDoc(data []byte, searchQuery string) (bool, error) {
	return searchInOle(data, "worddocument", searchQuery)
}

func SearchInPpt(data []byte, searchQuery string) (bool, error) {
	return searchInOle(data, "powerpoint document", searchQuery)
}

func SearchInXls(data []byte, searchQuery string) (bool, error) {
	return searchInOle(data, "workbook", searchQuery)
}
