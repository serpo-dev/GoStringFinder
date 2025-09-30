package helpers

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	reUnicode = regexp.MustCompile(`\\u(-?\d+)(.)?`)
	reHex     = regexp.MustCompile(`\\'([0-9a-fA-F]{2})`)
	reCmd     = regexp.MustCompile(`\\[a-zA-Z]+-?\d* ?`)
	reBraces  = regexp.MustCompile(`[{}]`)
	reSpaces  = regexp.MustCompile(`\s+`)
)

var cp1251ToUnicode = map[byte]rune{
	0xC0: 'А', 0xC1: 'Б', 0xC2: 'В', 0xC3: 'Г', 0xC4: 'Д', 0xC5: 'Е',
	0xC6: 'Ж', 0xC7: 'З', 0xC8: 'И', 0xC9: 'Й', 0xCA: 'К', 0xCB: 'Л',
	0xCC: 'М', 0xCD: 'Н', 0xCE: 'О', 0xCF: 'П', 0xD0: 'Р', 0xD1: 'С',
	0xD2: 'Т', 0xD3: 'У', 0xD4: 'Ф', 0xD5: 'Х', 0xD6: 'Ц', 0xD7: 'Ч',
	0xD8: 'Ш', 0xD9: 'Щ', 0xDA: 'Ъ', 0xDB: 'Ы', 0xDC: 'Ь', 0xDD: 'Э',
	0xDE: 'Ю', 0xDF: 'Я',
	0xE0: 'а', 0xE1: 'б', 0xE2: 'в', 0xE3: 'г', 0xE4: 'д', 0xE5: 'е',
	0xE6: 'ж', 0xE7: 'з', 0xE8: 'и', 0xE9: 'й', 0xEA: 'к', 0xEB: 'л',
	0xEC: 'м', 0xED: 'н', 0xEE: 'о', 0xEF: 'п', 0xF0: 'р', 0xF1: 'с',
	0xF2: 'т', 0xF3: 'у', 0xF4: 'ф', 0xF5: 'х', 0xF6: 'ц', 0xF7: 'ч',
	0xF8: 'ш', 0xF9: 'щ', 0xFA: 'ъ', 0xFB: 'ы', 0xFC: 'ь', 0xFD: 'э',
	0xFE: 'ю', 0xFF: 'я',
	0xA8: 'Ё', 0xB8: 'ё',
}

func decodeCP1251(b byte) rune {
	if r, ok := cp1251ToUnicode[b]; ok {
		return r
	}

	return rune(b)
}

func ExtractTextFromRTF(rtf string) string {
	rtf = reUnicode.ReplaceAllStringFunc(rtf, func(m string) string {
		g := reUnicode.FindStringSubmatch(m)
		code, _ := strconv.Atoi(g[1])
		if code < 0 {
			code += 65536
		}
		return string(rune(code))
	})

	rtf = reHex.ReplaceAllStringFunc(rtf, func(m string) string {
		g := reHex.FindStringSubmatch(m)
		val, _ := strconv.ParseUint(g[1], 16, 8)
		return string(decodeCP1251(byte(val)))
	})

	rtf = strings.ReplaceAll(rtf, `\{`, "{")
	rtf = strings.ReplaceAll(rtf, `\}`, "}")
	rtf = strings.ReplaceAll(rtf, `\\`, `\`)

	rtf = reCmd.ReplaceAllString(rtf, "")
	rtf = reBraces.ReplaceAllString(rtf, "")
	rtf = reSpaces.ReplaceAllString(rtf, " ")

	rtf = strings.TrimSpace(rtf)

	return rtf
}
