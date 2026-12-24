//go:build !windows

package main

import "time"

var processStarted = time.Now()

func preciseNow() time.Duration { return time.Since(processStarted) }
