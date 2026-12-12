package gooseutil

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// CheckDuplicateVersions returns an error that lists every version used by more than one item, or
// nil if all versions are unique. The key function returns the version and the source path of an
// item.
func CheckDuplicateVersions[T any](items []T, key func(T) (version int64, path string)) error {
	byVersion := make(map[int64][]string, len(items))
	for _, item := range items {
		version, path := key(item)
		byVersion[version] = append(byVersion[version], path)
	}
	var errs []error
	for _, version := range slices.Sorted(maps.Keys(byVersion)) {
		if paths := byVersion[version]; len(paths) > 1 {
			errs = append(errs, fmt.Errorf("found duplicate migration version %d: %s",
				version, strings.Join(paths, ", ")))
		}
	}
	return errors.Join(errs...)
}
