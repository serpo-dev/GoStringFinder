package helpers

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"unicode/utf16"
)

func ExtractTextFromXML(xmlData []byte) (string, error) {
	decoder := xml.NewDecoder(bytes.NewReader(xmlData))
	var textBuilder strings.Builder

	for {
		token, err := decoder.Token() 
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		switch t := token.(type) {
		case xml.CharData:
			textBuilder.Write(t)
		}
	}
	
	return textBuilder.String(), nil
}

func ExtractUTF16(data []byte) string {
	if len(data) < 2 {
		return ""
	}

	u16s := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i+=2 {
		u16 := uint16(data[i]) | uint16(data[i+1]) << 8 
		if u16 == 0 {
			continue
		}
		u16s = append(u16s, u16)
	}
	return string(utf16.Decode(u16s))
}