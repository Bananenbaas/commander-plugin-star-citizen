package catalog_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const maxHelloLine = 56 << 10

type fullEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Group   string `json:"group,omitempty"`
	Example string `json:"example,omitempty"`
	Set     string `json:"set,omitempty"`
	Choice  string `json:"choice,omitempty"`
	Confirm bool   `json:"confirm,omitempty"`
	Warning string `json:"warning,omitempty"`
}

func fullHello(t *testing.T) []byte {
	t.Helper()
	file := texts.English()
	var hello struct {
		Protocol int              `json:"protocol"`
		Values   []fullEntry      `json:"values"`
		Actions  []fullEntry      `json:"actions"`
		Signals  []protocol.Entry `json:"signals"`
	}
	offered := catalog.New(file).Hello([]string{catalog.FeatureConfirm})
	hello.Protocol, hello.Signals = protocol.Version, offered.Signals
	for _, v := range offered.Values {
		hello.Values = append(hello.Values, fullEntry{
			ID: v.ID, Name: v.Name, Group: file.Groups[catalog.GroupOfValue(v.ID)], Example: file.Values[v.ID].Example,
		})
	}
	for _, entry := range offered.Actions {
		a, _ := catalog.ActionByID(entry.ID)
		text := file.Actions[a.ID]
		hello.Actions = append(hello.Actions, fullEntry{
			ID: a.ID, Name: text.Name, Group: file.Groups[a.Group], Set: file.Sets[a.Set], Choice: text.Choice,
			Confirm: a.NeedsConfirm, Warning: text.Warning,
		})
	}
	if len(hello.Actions) != 193 {
		t.Errorf("%d actions", len(hello.Actions))
	}
	var line bytes.Buffer
	encoder := json.NewEncoder(&line)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(map[string]any{"hello": hello}); err != nil {
		t.Fatal(err)
	}
	return line.Bytes()
}

func TestHelloFitsInALine(t *testing.T) {
	var today bytes.Buffer
	if err := protocol.New(new(bytes.Buffer), &today).SendHello(catalog.New(texts.English()).Hello(nil)); err != nil {
		t.Fatal(err)
	}
	for name, line := range map[string][]byte{"today": today.Bytes(), "with every field": fullHello(t)} {
		t.Logf("the hello %s takes %d bytes", name, len(line))
		if len(line) > maxHelloLine || line[len(line)-1] != '\n' || bytes.Count(line, []byte("\n")) != 1 {
			t.Errorf("the hello %s takes %d bytes, at most %d fit", name, len(line), maxHelloLine)
		}
	}
	if bytes.Contains(today.Bytes(), []byte(`"group"`)) || bytes.Contains(today.Bytes(), []byte("destruct")) {
		t.Error("the hello of today holds what Commander does not know yet")
	}
}
