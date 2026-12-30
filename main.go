package main

import (
	"fmt"
	"log"
	"os"

	"github.com/chirag-juneja/setu/bencode"
)

func main() {
	path := "testdata/sample.torrent"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("failed to open %s: %v", path, err)
	}
	defer file.Close()

	val, err := bencode.Decode(file)
	if err != nil {
		log.Fatalf("failed to decode bencode %v", err)
	}

	dict, ok := val.(map[string]any)
	if !ok {
		log.Fatalf("expected root dictionary, got %T", val)
	}
	fmt.Println("=== Torrent Metadata ===")
	for k, v := range dict {
		if k == "info" {
			continue
		}
		fmt.Printf("%s: %v\n", k, v)
	}

	if info, ok := dict["info"].(map[string]any); ok {
		fmt.Println("\n=== Info Dictionary ===")
		for k, v := range info {
			if k == "pieces" {
				if p, ok := v.(string); ok {
					fmt.Printf("pieces: <%d bytes, %d SHA-1 hashes>\n", len(p), len(p)/20)
					continue
				}
			}
			fmt.Printf("%s: %v\n", k, v)
		}
	}
}
