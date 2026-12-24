package main

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32      = windows.NewLazySystemDLL("kernel32.dll")
	counter       = kernel32.NewProc("QueryPerformanceCounter")
	counterPerSec = func() int64 {
		var n int64
		kernel32.NewProc("QueryPerformanceFrequency").Call(uintptr(unsafe.Pointer(&n)))
		return n
	}()
)

func preciseNow() time.Duration {
	var n int64
	counter.Call(uintptr(unsafe.Pointer(&n)))
	return time.Duration(float64(n) / float64(counterPerSec) * float64(time.Second))
}
