package main

import (
	"io/fs"
	"regexp"
	"testing"
)

func TestOfflineReferences(t *testing.T) {
	// Each local command in the skill and the generated pages must resolve.
	ref := regexp.MustCompile("`goose docs ([a-z0-9][a-z0-9/-]*)`")
	check := func(source, text string) {
		for _, match := range ref.FindAllStringSubmatch(text, -1) {
			if _, err := pages.ReadFile("docs/" + match[1] + ".md"); err != nil {
				t.Errorf("%s references unknown topic %q", source, match[1])
			}
		}
	}
	check("SKILL.md", skill)
	err := fs.WalkDir(pages, "docs", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		page, err := pages.ReadFile(path)
		if err != nil {
			return err
		}
		check(path, string(page))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
