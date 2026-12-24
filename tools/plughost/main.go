package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Bananenbaas/commander/screen/internal/layout"
	"github.com/Bananenbaas/commander/screen/internal/plugin"
)

const markerFile = "plughost-test"

type event struct {
	AtMs    int64   `json:"at_ms"`
	Log     string  `json:"log,omitempty"`
	Changed bool    `json:"changed,omitempty"`
	Answer  *answer `json:"answer,omitempty"`
}

type answer struct {
	To      string            `json:"to"`
	Error   string            `json:"error,omitempty"`
	Plugin  *plugin.Info      `json:"plugin,omitempty"`
	Signals []string          `json:"signals,omitempty"`
	Values  map[string]string `json:"values,omitempty"`
}

func main() {
	dir := flag.String("dir", "", "the made-up configuration `folder` to run")
	flag.Parse()
	if err := requireMarker(*dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	newHost(*dir).serve(bufio.NewScanner(os.Stdin))
}

func requireMarker(dir string) error {
	if dir == "" {
		return errors.New("no folder given")
	}
	info, err := os.Lstat(filepath.Join(dir, markerFile))
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("refused: the folder holds no file %s, so it is not a test's folder", markerFile)
	}
	return nil
}

type host struct {
	manager   *plugin.Manager
	consented map[string]bool

	start  time.Time
	output sync.Mutex
}

func newHost(dir string) *host {
	h := &host{consented: make(map[string]bool), start: time.Now()}
	h.manager = plugin.New(plugin.Options{
		Dir:      dir,
		Version:  "plughost",
		Consent:  consentInMemory{},
		Logf:     func(format string, args ...any) { h.write(event{Log: fmt.Sprintf(format, args...)}) },
		OnChange: func() { h.write(event{Changed: true}) },
	})
	return h
}

func (h *host) serve(commands *bufio.Scanner) {
	h.manager.Start()
	defer h.manager.Close()
	for commands.Scan() {
		a := h.carryOut(commands.Text())
		a.To = commands.Text()
		h.write(event{Answer: &a})
	}
}

func (h *host) write(e event) {
	h.output.Lock()
	defer h.output.Unlock()
	e.AtMs = time.Since(h.start).Milliseconds()
	line, err := json.Marshal(e)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(line))
}

func (h *host) carryOut(command string) answer {
	kind, rest, _ := strings.Cut(command, " ")
	words := strings.Fields(rest)
	switch {
	case kind == "on" && len(words) == 1:
		return outcome(h.switchOn(words[0]))
	case kind == "off" && len(words) == 1:
		return outcome(h.manager.SetOn(words[0], false, false))
	case kind == "action" && len(words) == 2:
		return outcome(h.manager.Action(words[0], words[1]))
	case kind == "state" && len(words) >= 1:
		return h.state(words[0], words[1:])
	case kind == "loadlayout" && rest != "":
		return outcome(loadLayout(rest))
	}
	return outcome(errors.New("unknown command"))
}

func outcome(err error) answer {
	if err != nil {
		return answer{Error: err.Error()}
	}
	return answer{}
}

func (h *host) switchOn(id string) error {
	answersTheQuestion := !h.consented[id]
	err := h.manager.SetOn(id, true, answersTheQuestion)
	if err == nil {
		h.consented[id] = true
	}
	return err
}

func (h *host) state(id string, valueIDs []string) answer {
	a := answer{
		Signals: slices.Sorted(maps.Keys(h.manager.Signals())),
		Values:  make(map[string]string),
	}
	for _, info := range h.manager.List() {
		if info.ID == id {
			a.Plugin = &info
		}
	}
	if a.Plugin == nil {
		return outcome(plugin.ErrUnknown)
	}
	for _, valueID := range valueIDs {
		shows := &layout.PluginValue{Plugin: id, Value: valueID, Text: layout.ValueMark}
		a.Values[valueID] = h.manager.Fill(layout.Button{Shows: shows}).Title
	}
	return a
}

func loadLayout(dir string) error {
	if err := requireMarker(dir); err != nil {
		return err
	}
	if _, err := layout.Load(dir); err != nil {
		return err
	}
	_, err := layout.LoadPad(dir, nil)
	return err
}

type consentInMemory struct{}

func (consentInMemory) Load() (allowed map[string]string, ignored []string, takenOver bool, err error) {
	return map[string]string{}, nil, true, nil
}

func (consentInMemory) Save(id, fingerprint string) error { return nil }

func (consentInMemory) TakeOver(map[string]string) (taken bool, err error) { return false, nil }
