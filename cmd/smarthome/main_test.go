package main

import (
	"bytes"
	"testing"

	"github.com/ubunatic/smarthome/internal/cli"
)

func TestSmarthomeCLIHelp(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error executing root help: %v", err)
	}

	if buf.Len() == 0 {
		t.Errorf("expected help output, got empty buffer")
	}
}
