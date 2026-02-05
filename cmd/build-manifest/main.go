package main

import (
	"encoding/json"
	"fmt"
	"os"

	updater "github.com/tortxof/zing-update"
)

func main() {
	// Get path from first arg.
	if len(os.Args) < 2 {
		fmt.Println("missing argument")
		os.Exit(1)
	}

	manifest, err := updater.BuildManifest(os.Args[1], "0.0.0")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "")
	if err := enc.Encode(manifest); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
