package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestUsageRejectsUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"unknown"}, &out); err == nil {
		t.Fatal("unknown command accepted")
	}
}

func TestHelp(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--help"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "setup") || !strings.Contains(out.String(), "update") {
		t.Fatalf("missing commands: %s", out.String())
	}
}
