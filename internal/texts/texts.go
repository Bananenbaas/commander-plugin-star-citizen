package texts

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"sync"
)

type Value struct {
	Name     string   `json:"name"`
	Examples []string `json:"example"`
}

type Action struct {
	Name    string `json:"name"`
	Choice  string `json:"choice,omitempty"`
	Warning string `json:"warning,omitempty"`
}

type Texts struct {
	Groups  map[string]string `json:"groups"`
	Values  map[string]Value  `json:"values"`
	Sets    map[string]string `json:"sets"`
	Actions map[string]Action `json:"actions"`
	Signals map[string]string `json:"signals"`
	Words   map[Word]string   `json:"words"`
}

//go:embed en.json
var english []byte

var English = sync.OnceValue(func() *Texts {
	t, err := parse(english)
	if err != nil {
		panic(err)
	}
	return t
})

func parse(file []byte) (*Texts, error) {
	decoder := json.NewDecoder(bytes.NewReader(file))
	decoder.DisallowUnknownFields()
	t := &Texts{}
	return t, decoder.Decode(t)
}
