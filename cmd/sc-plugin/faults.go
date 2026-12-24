package main

import "fmt"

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
		kind := fmt.Sprintf("%T", fault)
		if f.known[kind] {
			return
		}
		f.known[kind] = true
		f.log("fault in " + f.place + ": " + kind)
	}()
	do()
}
