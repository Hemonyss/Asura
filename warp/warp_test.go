package warp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseMode(t *testing.T) {
	mode, err := parseMode([]byte(`{"settings":{"operation_mode":"warp+doh"}}`))
	if err != nil || mode != "warp+doh" {
		t.Fatalf("mode = %q, %v", mode, err)
	}

	if _, err := parseMode([]byte(`{"settings":{}}`)); err == nil {
		t.Fatal("empty mode accepted")
	}
	if _, err := parseMode([]byte(`not json`)); err == nil {
		t.Fatal("invalid json accepted")
	}
}

func TestCurrentMode(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "warp-cli")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho '{\"settings\":{\"operation_mode\":\"tunnel_only\"}}'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	mode, err := CurrentMode()
	if err != nil || mode != "tunnel_only" {
		t.Fatalf("mode = %q, %v", mode, err)
	}
}

func TestExcludesRoundTrip(t *testing.T) {
	t.Setenv("ASURA_CONFIG_DIR", t.TempDir())

	path, err := ExcludePath()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != excludesName {
		t.Fatalf("path = %q", path)
	}

	if text, err := LoadExcludes(); err != nil || text != "" {
		t.Fatalf("missing file: %q, %v", text, err)
	}

	want := "example.com\nother.example\n"
	if err := SaveExcludes(want); err != nil {
		t.Fatal(err)
	}
	if text, err := LoadExcludes(); err != nil || text != want {
		t.Fatalf("got %q, %v", text, err)
	}
}
