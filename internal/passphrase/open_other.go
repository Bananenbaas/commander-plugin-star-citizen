//go:build !windows

package passphrase

import "os"

// openShared opens a file for reading.
func openShared(path string) (*os.File, error) { return os.Open(path) }
