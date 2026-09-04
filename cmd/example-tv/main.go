package main

import (
	"os"

	"github.com/ubunatic/smarthome/internal/cli"
)

func main() {
	if err := cli.ExecuteTV(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}
