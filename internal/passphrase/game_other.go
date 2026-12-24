//go:build !windows

package passphrase

// RunningGame gives the zero value: the game runs on Windows only.
func RunningGame() Game { return Game{} }
