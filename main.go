package main

import (
	"os"

	"github.com/devadathanmb/licenser-cli/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
