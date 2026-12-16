//go:build linux

package goose

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

// Not parallel: the file size limit applies to the whole process.
func TestCreateWriteError(t *testing.T) {
	var prev syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &prev); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()

	// Allow only part of the template to be written before the write fails.
	limit := syscall.Rlimit{Cur: 8, Max: prev.Max}
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	err := Create(nil, dir, "add_users", "sql")
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &prev); err != nil {
		t.Fatal(err)
	}

	if !errors.Is(err, syscall.EFBIG) {
		t.Fatalf("want EFBIG, got %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("failed write left %d migration files", len(files))
	}
}
