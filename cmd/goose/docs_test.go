package main

import (
	"regexp"
	"testing"

	"github.com/pressly/goose/src/content"
)

func TestSkillReferences(t *testing.T) {
	ref := regexp.MustCompile("`goose docs ([a-z0-9][a-z0-9/-]*)`")
	for _, match := range ref.FindAllStringSubmatch(skill, -1) {
		if _, err := docbundle.Read(match[1]); err != nil {
			t.Errorf("SKILL.md references unknown topic %q: %v", match[1], err)
		}
	}
}
