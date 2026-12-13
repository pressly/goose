// Command syncdocs unpacks the offline pages from a local build of the docs branch.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type export struct {
	Version int `json:"version"`
	Count   int `json:"count"`
	Pages   []struct {
		Topic    string `json:"topic"`
		Markdown string `json:"markdown"`
	} `json:"pages"`
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: syncdocs cli-docs.json staging-directory")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatalf("%v. Run npm run build in the docs worktree first.", err)
	}
	if err := unpack(data, os.Args[2]); err != nil {
		log.Fatalf("%s: %v", os.Args[1], err)
	}
}

var validTopic = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*(/[a-z0-9][a-z0-9-]*)*$`)

func unpack(data []byte, dir string) error {
	var docs export
	if err := json.Unmarshal(data, &docs); err != nil {
		return err
	}
	if docs.Version != 1 {
		return fmt.Errorf("unsupported CLI export version %d", docs.Version)
	}
	if docs.Count != len(docs.Pages) {
		return fmt.Errorf("expected %d pages, got %d", docs.Count, len(docs.Pages))
	}
	seen := make(map[string]bool)
	for _, page := range docs.Pages {
		if !validTopic.MatchString(page.Topic) || strings.HasPrefix(page.Topic, "blog/") {
			return fmt.Errorf("invalid topic %q", page.Topic)
		}
		if seen[page.Topic] {
			return fmt.Errorf("duplicate topic %q", page.Topic)
		}
		if strings.TrimSpace(page.Markdown) == "" {
			return fmt.Errorf("empty page %q", page.Topic)
		}
		seen[page.Topic] = true
	}
	if !seen["index"] {
		return fmt.Errorf("missing index topic")
	}
	for _, page := range docs.Pages {
		path := filepath.Join(dir, page.Topic+".md")
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(page.Markdown), 0644); err != nil {
			return err
		}
	}
	return nil
}
