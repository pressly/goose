package docbundle

import (
	"errors"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestTopics(t *testing.T) {
	topics, err := Topics()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(topics, "index") || !slices.Contains(topics, "migrations/sql") {
		t.Fatal(topics)
	}
	ref := regexp.MustCompile("`goose docs ([a-z0-9][a-z0-9/-]*)`")
	for _, topic := range topics {
		t.Run(topic, func(t *testing.T) {
			if strings.HasPrefix(topic, "blog/") {
				t.Fatal("unexpected blog post")
			}
			text, err := Read(topic)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(text, "# ") || strings.Contains(text, "](/goose/") {
				t.Fatal("expected offline Markdown")
			}
			for _, match := range ref.FindAllStringSubmatch(text, -1) {
				if !slices.Contains(topics, match[1]) {
					t.Errorf("unknown topic %q", match[1])
				}
			}
		})
	}
	if _, err := Read("../go.mod"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFormat(t *testing.T) {
	source := "---\ntitle: 'SQL: examples'\ndescription: Read this.\n---\n\n" +
		":::caution\nSee [SQL](/goose/migrations/sql/#up).\n:::\n\n" +
		"```sql title=\"a.sql\" {1}\n-- [SQL](/goose/migrations/sql/)\n```\n"
	want := "# SQL: examples\n\n> Read this.\n\n> **Caution**\n> See SQL (`goose docs migrations/sql`).\n\n" +
		"```sql title=\"a.sql\"\n-- [SQL](/goose/migrations/sql/)\n```\n"
	got, err := format(source)
	if err != nil || got != want {
		t.Fatalf("format() = %q, %v", got, err)
	}
}
