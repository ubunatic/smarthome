package main

import (
	"os"

	"github.com/ubunatic/smarthome/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
