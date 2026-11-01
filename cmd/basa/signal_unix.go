//go:build unix

package main

import (
	"os/signal"
	"syscall"
)

// Ignore SIGPIPE so a closed stdout pipe returns EPIPE to the writer instead
// of terminating the process. The interpreter converts that error into a
// normal runtime error and exit code 1, matching the documented contract.
func init() {
	signal.Ignore(syscall.SIGPIPE)
}
