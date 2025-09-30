package main

import (
	"fmt"
	"log"
	"os"

	search "string-finder/internal/core"
)

func main() {

	if len(os.Args) < 3 {
		fmt.Println("Using: go run ./cmd/main.go <DIRECTORY> <QUERY_STRING>")
	}
	
	rootDir := os.Args[1]
	searchQuery := os.Args[2]

	if err := search.Search(rootDir, searchQuery); err != nil {
		log.Fatal(err)
	}
}