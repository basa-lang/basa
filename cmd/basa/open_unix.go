//go:build unix

package main

import (
	"os"
	"syscall"
)

// openSourceFile opens with O_NONBLOCK so a FIFO or device can be inspected
// and rejected instead of blocking the process before the handle check.
func openSourceFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)

	if err != nil {
		return nil, err
	}

	if err := syscall.SetNonblock(int(file.Fd()), false); err != nil {
		_ = file.Close()
		return nil, err
	}

	return file, nil
}
