package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnpack(t *testing.T) {
	dir := t.TempDir()
	data := []byte(`{"version":1,"count":2,"pages":[
		{"topic":"index","markdown":"# Introduction\n"},
		{"topic":"migrations/sql","markdown":"# SQL\n\n## Optional\n\n- [link](example.md)\n"}
	]}`)
	if err := unpack(data, dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "migrations", "sql.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "# SQL\n\n## Optional\n\n- [link](example.md)\n" {
		t.Fatalf("unexpected Markdown: %q", got)
	}
}

func TestRejectInvalidExport(t *testing.T) {
	const index = `{"topic":"index","markdown":"# Intro"}`
	for name, input := range map[string]string{
		"truncated":       `{"version":1,`,
		"unknown version": `{"version":2,"count":1,"pages":[` + index + `]}`,
		"missing page":    `{"version":1,"count":2,"pages":[` + index + `]}`,
		"missing index":   `{"version":1,"count":0,"pages":[]}`,
		"duplicate":       `{"version":1,"count":2,"pages":[` + index + `,` + index + `]}`,
		"empty":           `{"version":1,"count":1,"pages":[{"topic":"index","markdown":" "}]}`,
		"path escape":     `{"version":1,"count":2,"pages":[` + index + `,{"topic":"../escape","markdown":"x"}]}`,
		"post":            `{"version":1,"count":2,"pages":[` + index + `,{"topic":"blog/post","markdown":"x"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := unpack([]byte(input), dir); err == nil {
				t.Fatal("accepted invalid export")
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
				t.Fatalf("expected empty directory, got %v, %v", entries, err)
			}
		})
	}
}
