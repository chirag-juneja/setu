package main

import (
	"fmt"
	"log"
	"os"

	"github.com/chirag-juneja/setu/torrent"
)

func main() {
	path := "testdata/sample.torrent"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	torrentfile, err := torrent.Open(path)
	if err != nil {
		log.Fatalf("failed to extract metainfo", err)
	}
	fmt.Println("\n=== Torrent MetaInfo ===")
	fmt.Println("Announce:", torrentfile.Announce)
	fmt.Println("InfoHash:", torrentfile.InfoHash)
	fmt.Println("Count of PieceHashes:", len(torrentfile.PieceHashes))
	fmt.Println("PieceLength:", torrentfile.PieceLength)
	fmt.Println("Length:", torrentfile.Length)
	fmt.Println("Name:", torrentfile.Name)
}
