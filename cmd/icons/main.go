// Command icons regenerates the Android launcher icon resources from art/icon.
package main

import (
	"flag"
	"fmt"
	"maps"
	"os"

	"github.com/ubunatic/smarthome/internal/iconsvg"
)

func main() {
	root := flag.String("root", ".", "repository root that contains art/icon")
	flag.Parse()
	files, err := iconsvg.Generate(*root)
	if err != nil {
		fail(err)
	}
	legacy, err := iconsvg.GenerateLegacy(*root)
	if err != nil {
		fail(err)
	}
	maps.Copy(files, legacy)
	changed, err := iconsvg.Write(*root, files)
	if err != nil {
		fail(err)
	}
	for _, name := range changed {
		fmt.Println("updated", name)
	}
	if len(changed) == 0 {
		fmt.Println("icons up to date")
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "icons:", err)
	os.Exit(1)
}
