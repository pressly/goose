package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

//go:embed docs
var pages embed.FS

//go:embed goose-migrations/SKILL.md
var skill string

func printDocs(args []string, all bool) error {
	const usage = "usage: goose docs [TOPIC | search QUERY | -all]"
	var query string
	switch {
	case all && len(args) > 0:
		return errors.New(usage)
	case len(args) == 0:
		if !all {
			fmt.Println(usage)
			fmt.Println("Run 'goose skill' for migration instructions for coding agents.")
			fmt.Println()
		}
	case args[0] == "search":
		query = strings.ToLower(strings.TrimSpace(strings.Join(args[1:], " ")))
		if query == "" {
			return errors.New(usage)
		}
	case len(args) == 1:
		page, err := pages.ReadFile("docs/" + args[0] + ".md")
		if err != nil {
			return fmt.Errorf("unknown topic %q. Run 'goose docs' to list topics", args[0])
		}
		_, err = os.Stdout.Write(page)
		return err
	default:
		return errors.New(usage)
	}

	found := false
	err := fs.WalkDir(pages, "docs", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		data, err := pages.ReadFile(path)
		if err != nil {
			return err
		}
		topic := strings.TrimSuffix(strings.TrimPrefix(path, "docs/"), ".md")
		page := string(data)
		switch {
		case all:
			_, err = fmt.Printf("<!-- goose docs %s -->\n\n%s\n", topic, page)
		case query != "":
			for line := range strings.Lines(page) {
				if strings.Contains(strings.ToLower(line), query) {
					_, err = fmt.Printf("%-34s %s\n", topic, strings.TrimSpace(line))
					found = true
					break
				}
			}
		default:
			title, _, _ := strings.Cut(page, "\n")
			_, err = fmt.Printf("%-34s %s\n", topic, strings.TrimPrefix(title, "# "))
		}
		return err
	})
	if err != nil {
		return err
	}
	if query != "" && !found {
		return fmt.Errorf("no matches for %q. Run 'goose docs' to list topics", query)
	}
	return nil
}

func runSkill(args []string) error {
	if len(args) == 0 {
		_, err := fmt.Print(skill)
		return err
	}
	if len(args) != 1 || args[0] != "install" {
		return errors.New("usage: goose skill [install]")
	}
	const dir = ".agents/skills/goose-migrations"
	const path = dir + "/SKILL.md"
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(skill)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	fmt.Println("Installed", path)
	return nil
}
