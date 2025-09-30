package searchers

import (
	"archive/zip"
	"bytes"
	"io"
	"path/filepath"
	"strings"

	"string-finder/internal/helpers"
)

func ProcessZip(r io.ReaderAt, size int64, basePath, query string, results *[]string) error {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil
	}

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}

		subName := strings.ReplaceAll(f.Name, "\\", "/")
		subPath := filepath.ToSlash(basePath + "/" + subName)
		subExt := strings.ToLower(filepath.Ext(subName))

		rc, err := f.Open()
		if err != nil {
			continue
		}
		if helpers.IsArchive(subExt) {
			if subExt == ".rar" {
				ProcessRar(rc, subPath, query, results)
				rc.Close()
			} else {
				subData, err := io.ReadAll(rc)
				rc.Close()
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
			data, err := io.ReadAll(rc)
			if err != nil {
				return nil
			}

			found, _ := SearchInFile(subExt, data, query)
			if found {
				*results = append(*results, subPath)
			}
		} else {
			rc.Close()
		}
	}

	return nil
}
