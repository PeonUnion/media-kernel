package main

import (
	"os"

	"github.com/peon-union/media-kernel/internal/cli/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
