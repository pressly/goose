// Package docbundle provides the Goose guides and reference pages for offline use.
package docbundle

import (
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Blog posts live one level deeper, under docs/blog/<year>.
//
//go:embed docs/*.md docs/*/*.md
var pages embed.FS

// Topics returns the topic names in lexical order.
func Topics() ([]string, error) {
	var topics []string
	err := fs.WalkDir(pages, "docs", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		topics = append(topics, strings.TrimSuffix(strings.TrimPrefix(path, "docs/"), ".md"))
		return nil
	})
	return topics, err
}

// Read returns a topic as Markdown with offline cross-references.
func Read(topic string) (string, error) {
	data, err := pages.ReadFile("docs/" + topic + ".md")
	if err != nil {
		return "", err
	}
	page, err := format(strings.ReplaceAll(string(data), "\r\n", "\n"))
	if err != nil {
		return "", fmt.Errorf("%s: %w", topic, err)
	}
	return page, nil
}

var (
	link      = regexp.MustCompile(`\[([^\]]+)\]\(/goose/([a-z0-9/-]*?)/?(#[^)]*)?\)`)
	fenceAttr = regexp.MustCompile(`[ \t]+(frame="[^"]*"|\{[0-9, -]+\})`)
)

func format(source string) (string, error) {
	source, start := strings.CutPrefix(source, "---\n")
	header, body, end := strings.Cut(source, "\n---\n")
	if !start || !end || strings.TrimSpace(body) == "" {
		return "", fmt.Errorf("expected frontmatter and a page body")
	}
	var meta struct{ Title, Description string }
	if err := yaml.Unmarshal([]byte(header), &meta); err != nil {
		return "", err
	}
	if meta.Title == "" {
		return "", fmt.Errorf("missing title")
	}

	var out strings.Builder
	fmt.Fprintf(&out, "# %s\n\n", meta.Title)
	if meta.Description != "" {
		fmt.Fprintf(&out, "> %s\n\n", meta.Description)
	}
	var code, aside bool
	for line := range strings.SplitSeq(strings.TrimSpace(body), "\n") {
		switch {
		case strings.HasPrefix(strings.TrimSpace(line), "```"):
			if !code {
				line = fenceAttr.ReplaceAllString(line, "")
			}
			code = !code
		case code:
			// Keep examples and terminal output intact.
		case line == ":::" && aside:
			aside = false
			continue
		case strings.HasPrefix(line, ":::"):
			kind, title, _ := strings.Cut(line[3:], "[")
			switch kind {
			case "note", "tip", "caution", "danger":
				if title == "" {
					title = strings.ToUpper(kind[:1]) + kind[1:]
				}
			default:
				return "", fmt.Errorf("unknown aside %q", line)
			}
			fmt.Fprintf(&out, "> **%s**\n", strings.TrimSuffix(title, "]"))
			aside = true
			continue
		default:
			line = strings.ReplaceAll(line, "](/goose/)", "](/goose/index/)")
			line = link.ReplaceAllString(line, "$1 (`goose docs $2`)")
		}
		if aside {
			out.WriteString("> ")
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	if code || aside {
		return "", fmt.Errorf("unclosed code block or aside")
	}
	return out.String(), nil
}
