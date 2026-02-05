package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"

	updater "github.com/tortxof/zing-update"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("missing argument")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	var manifest updater.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	buf := make([]byte, 8*1024*1024)
	for _, node := range manifest.Nodes {
		file, err := os.Open(node.Path)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer file.Close()
		for _, chunk := range node.Chunks {
			bytesRead, err := file.ReadAt(buf[:chunk.Length], int64(chunk.Offset))
			if err != nil {
				fmt.Println("error reading file chunk")
				os.Exit(1)
			}
			if bytesRead != int(chunk.Length) {
				fmt.Printf("chunk length mismatch: expected %v, got %v\n", chunk.Length, bytesRead)
				os.Exit(1)
			}
			hash := sha256.Sum256(buf[:chunk.Length])
			if hash != chunk.Hash {
				fmt.Printf("file chunk starting at %v is different\n", chunk.Offset)
				fmt.Println(node.Path)
			}
		}
	}
}
