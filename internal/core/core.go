package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"string-finder/internal/helpers"
	"string-finder/internal/searchers"
)


func Search(rootDir, searchQuery string) error {
	var results []string

	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))

		if helpers.IsArchive(ext) {
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()

			fi, err := f.Stat()
			if err != nil {
				return err
			}

			size := fi.Size()

			var perr error
			switch ext {
			case ".zip":
				perr = searchers.ProcessZip(f, size, path, searchQuery, &results)
			case ".7z":
				perr = searchers.Process7z(f, size, path, searchQuery, &results)
			case ".rar":
				perr = searchers.ProcessRar(f, path, searchQuery, &results)
			}
			if perr != nil {
				fmt.Fprintf(os.Stderr, "error searching in %s: %v\n", path, perr)
			}

		} else if helpers.IsSupported(ext) {
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}

			found, searchErr := searchers.SearchInFile(ext, data, searchQuery)
			if searchErr != nil {
				fmt.Fprintf(os.Stderr, "error searching in %s: %v\n", path, searchErr)
				return nil
			}

			if found {
				results = append(results, strings.ReplaceAll(path, "\\", "/"))
			}
		}

		return nil
	})

	if err != nil {
		return nil
	}

	outFile := "output.txt"
	f, err := os.Create(outFile)
	if err != nil {
		return err
	}
	defer f.Close()

	fmt.Fprintf(f, "Found results: %d\n", len(results))
	for _, r := range results {
		fmt.Fprintf(f, "%s\n", r)
	}

	fmt.Printf("Результаты сохранены в %s\n", outFile)
	return nil
}
