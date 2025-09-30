package searchers

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"

	"string-finder/internal/helpers"

	"github.com/nwaples/rardecode/v2"
)

func ProcessRar(r io.Reader, basePath, query string, results *[]string) error {
	rr, err := rardecode.NewReader(r)
	if err != nil {
		return nil
	}

	for {
		hdr, err := rr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil
		}

		if hdr.IsDir {
			continue
		}

		subPath := filepath.ToSlash(basePath + "/" + hdr.Name)
		subExt := strings.ToLower(filepath.Ext(hdr.Name))

		if helpers.IsArchive(subExt) {
			if subExt == ".rar" {
				ProcessRar(rr, subPath, query, results)
			} else {
				subData, err := io.ReadAll(rr)
				if err != nil {
					continue
				}
				br := bytes.NewReader(subData)
				if subExt == ".zip" {
					ProcessZip(br, int64(len(subData)), subPath, query, results)
				} else if subExt == ".7z" {
					Process7z(br, int64(len(subData)), subPath, query, results)
				}
			}
		} else if helpers.IsSupported(subExt) {
			data, err := io.ReadAll(rr)
			if err != nil {
				return nil
			}

			found, _ := SearchInFile(subExt, data, query)
			if found {
				*results = append(*results, subPath)
			}
		} else {
			io.Copy(io.Discard, rr)
		}
	}

	return nil
}
