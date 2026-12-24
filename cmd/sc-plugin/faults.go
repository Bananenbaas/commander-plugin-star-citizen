package main

import (
	"fmt"
	"runtime"
	"strings"
)

const (
	modulePath        = "github.com/Bananenbaas/commander-plugin-star-citizen/"
	maxFaultsPerPlace = 10
)

type faults struct {
	place string
	log   func(string)
	known map[string]bool
}

func newFaults(place string, log func(string)) *faults {
	return &faults{place: place, log: log, known: make(map[string]bool)}
}

func (f *faults) contain(do func()) {
	defer func() {
		fault := recover()
		if fault == nil {
			return
		}
		what := fmt.Sprintf("%T at %s", fault, panickingLine())
		if f.known[what] || len(f.known) == maxFaultsPerPlace {
			return
		}
		f.known[what] = true
		f.log("fault in " + f.place + ": " + what)
	}()
	do()
}

func panickingLine() string {
	const maxDepth = 64
	callers := make([]uintptr, maxDepth)
	frames := runtime.CallersFrames(callers[:runtime.Callers(1, callers)])
	panicSeen := false
	for {
		frame, more := frames.Next()
		name, own := ownFunction(frame.Function)
		switch {
		case frame.Function == "runtime.gopanic":
			panicSeen = true
		case panicSeen && own:
			return fmt.Sprintf("%s:%d", name, frame.Line)
		}
		if !more {
			return "an unknown line"
		}
	}
}

func ownFunction(function string) (name string, own bool) {
	if name, own = strings.CutPrefix(function, modulePath); own {
		return name, true
	}
	if strings.HasPrefix(function, "main.") {
		return function, true
	}
	return "", false
}
