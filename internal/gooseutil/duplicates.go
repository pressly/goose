package gooseutil

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// VersionCheck tracks the source paths of duplicate migration versions.
type VersionCheck struct {
	first      map[int64]string
	duplicates map[int64][]string
}

// NewVersionCheck prepares a check for the expected number of migrations.
func NewVersionCheck(size int) *VersionCheck {
	return &VersionCheck{
		first:      make(map[int64]string, size),
		duplicates: make(map[int64][]string),
	}
}

// Add records a migration version and its source path.
func (c *VersionCheck) Add(version int64, path string) {
	first, ok := c.first[version]
	if !ok {
		c.first[version] = path
		return
	}
	paths := c.duplicates[version]
	if len(paths) == 0 {
		paths = append(paths, first)
	}
	c.duplicates[version] = append(paths, path)
}

// Err lists all duplicate versions in ascending order.
func (c *VersionCheck) Err() error {
	if len(c.duplicates) == 0 {
		return nil
	}
	var errs []error
	for _, version := range slices.Sorted(maps.Keys(c.duplicates)) {
		errs = append(errs, fmt.Errorf("found duplicate migration version %d: %s",
			version, strings.Join(c.duplicates[version], ", ")))
	}
	return errors.Join(errs...)
}
