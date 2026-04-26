package main

import (
	"github.com/basheer/go-notes-cli/cmd"
	"github.com/basheer/go-notes-cli/storage"
	"os"
	"fmt"
)

func main() {
	if err := storage.InitStorage(); err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing storage: %v\n", err)
		os.Exit(1)
	}

	cmd.Execute()
}
