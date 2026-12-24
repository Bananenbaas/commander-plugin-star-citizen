package main

import (
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/outbox"
)

func recordedFaults() (f *faults, logged *[]string) {
	logged = new([]string)
	return newFaults("a frame", func(line string) { *logged = append(*logged, line) }), logged
}

func wantsMatches(t *testing.T, got []string, patterns ...string) {
	t.Helper()
	if !slices.EqualFunc(got, patterns, func(line, pattern string) bool {
		return regexp.MustCompile("^" + pattern + "$").MatchString(line)
	}) {
		t.Errorf("got %q, want matches of %q", got, patterns)
	}
}

func TestFaultNamesThePlaceInThePlugin(t *testing.T) {
	f, logged := recordedFaults()
	l := &loop{box: outbox.New(nil), faults: f}
	for range 2 {
		l.showFrame(frametest.Pilot())
		l.tick()
	}
	wantsMatches(t, *logged,
		`fault in a frame: runtime\.errorString at internal/catalog\.\(\*Catalog\)\.Frame:\d+`,
		`fault in a frame: runtime\.errorString at internal/catalog\.\(\*\w+\)\.\w+:\d+`)
}

func TestFaultInALibraryNamesItsCaller(t *testing.T) {
	f, logged := recordedFaults()
	f.contain(func() { reflect.ValueOf(1).Len() })
	wantsMatches(t, *logged,
		`fault in a frame: \*reflect\.ValueError at cmd/sc-plugin\.TestFaultInALibraryNamesItsCaller\.func1:\d+`)
}

func TestSameTypeAtAnotherLineIsAnotherFault(t *testing.T) {
	f, logged := recordedFaults()
	var none *catalog.Action
	for range 3 {
		f.contain(func() { _ = none.ID })
		f.contain(func() { _ = none.Game })
	}
	if len(*logged) != 2 || (*logged)[0] == (*logged)[1] {
		t.Errorf("logged %q", *logged)
	}
}

func TestNumberOfFaultsIsLimited(t *testing.T) {
	f, logged := recordedFaults()
	for i := range 100 {
		arrayOfThisLength := reflect.ArrayOf(i, reflect.TypeFor[int]())
		f.contain(func() { panic(reflect.Zero(arrayOfThisLength).Interface()) })
	}
	if places := 2; len(*logged)*places != 20 {
		t.Errorf("%d faults logged for one of %d places", len(*logged), places)
	}
}

func TestOwnFunction(t *testing.T) {
	for function, want := range map[string]string{
		"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog.read": "internal/catalog.read",
		"main.(*loop).showFrame.func1":                                   "main.(*loop).showFrame.func1",
		"github.com/Bananenbaas/commander-plugins/protocol.(*Conn).Send": "",
		"runtime.panicmem": "",
		"maintenance.Run":  "",
	} {
		if got, own := ownFunction(function); got != want || own != (want != "") {
			t.Errorf("%s: got %q, %v", function, got, own)
		}
	}
}
