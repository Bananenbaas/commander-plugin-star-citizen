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
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Bananenbaas/commander/screen/internal/action"
	"github.com/Bananenbaas/commander/screen/internal/layout"
	"github.com/Bananenbaas/commander/screen/internal/plugin"
)

const markerFile = "plughost-test"

var errAskedAgain = errors.New("Commander asks for consent again")

type event struct {
	AtMs    int64   `json:"at_ms"`
	Log     string  `json:"log,omitempty"`
	Changed bool    `json:"changed,omitempty"`
	Failed  string  `json:"failed,omitempty"`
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
	changed := func() { h.write(event{Changed: true}) }
	options := plugin.Options{
		Dir:      dir,
		Version:  "plughost",
		Consent:  consentStore(),
		Logf:     func(format string, args ...any) { h.write(event{Log: fmt.Sprintf(format, args...)}) },
		OnChange: changed,
	}
	if separate := reflect.ValueOf(&options).Elem().FieldByName("OnValues"); separate.IsValid() {
		separate.Set(reflect.ValueOf(changed))
	}
	h.manager = plugin.New(options)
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
		_, err := h.manager.SetOn(words[0], false, "")
		return outcome(err)
	case kind == "action" && len(words) == 2:
		return outcome(h.action(words[0], words[1], false))
	case kind == "held" && len(words) == 2:
		return outcome(h.action(words[0], words[1], true))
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
	question, err := h.manager.SetOn(id, true, "")
	if err != nil || question == nil {
		return err
	}
	if h.consented[id] {
		return errAskedAgain
	}
	h.consented[id] = true
	_, err = h.manager.SetOn(id, true, question.Files)
	return err
}

func (h *host) action(id, name string, held bool) error {
	switch send := any(h.manager.Action).(type) {
	case func(string, string) error:
		return send(id, name)
	case func(action.Plugin, bool) error:
		return send(action.Plugin{Plugin: id, Action: name}, held)
	case func(action.Plugin, bool, func(error)) error:
		return send(action.Plugin{Plugin: id, Action: name}, held, func(err error) {
			if err != nil {
				h.write(event{Failed: name})
			}
		})
	}
	return errors.New("this version of Commander takes actions in another way")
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

func consentStore() plugin.ConsentStore {
	for _, store := range []any{consentInMemory{}, consentWithTakeOver{}} {
		if fitting, ok := store.(plugin.ConsentStore); ok {
			return fitting
		}
	}
	panic("this version of Commander keeps consent in another way")
}

type consentInMemory struct{}

func (consentInMemory) Load() (allowed map[string]string, ignored []string, err error) {
	return map[string]string{}, nil, nil
}

func (consentInMemory) Save(id, fingerprint string) error { return nil }

type consentWithTakeOver struct{}

func (consentWithTakeOver) Load() (allowed map[string]string, ignored []string, takenOver bool, err error) {
	return map[string]string{}, nil, true, nil
}

func (consentWithTakeOver) Save(id, fingerprint string) error { return nil }

func (consentWithTakeOver) TakeOver(map[string]string) (taken bool, err error) { return false, nil }
