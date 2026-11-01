//go:build unix

package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestOpenSourceFileDoesNotBlockOnFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "source.fifo")

	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skipf("cannot create FIFO: %v", err)
	}

	file, err := openSourceFile(path)

	if err != nil {
		t.Fatalf("openSourceFile blocked or failed on FIFO: %v", err)
	}

	defer func() {
		_ = file.Close()
	}()

	info, err := file.Stat()

	if err != nil {
		t.Fatalf("stat FIFO: %v", err)
	}

	if info.Mode().IsRegular() {
		t.Fatal("FIFO was reported as a regular file")
	}
}

func TestCLIRejectsFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "source.fifo")

	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skipf("cannot create FIFO: %v", err)
	}

	code, _, stderr := runCLI(t, []string{path}, "")

	if code != 2 || !strings.Contains(stderr, "bukan berkas biasa") {
		t.Fatalf("unexpected FIFO result: code=%d stderr=%q", code, stderr)
	}
}
