//go:build !unix

package main

import "os"

// openSourceFile opens the path normally. The caller validates the opened
// handle, which catches Windows named pipes that os.Stat reports as regular.
func openSourceFile(path string) (*os.File, error) {
	return os.Open(path)
}
