package templatecheck

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const (
	repoRoot = "../.."
	pluginID = "star-citizen"

	profileFile      = "profiles/star-citizen.toml"
	padFile          = "devices/displaypad/profiles/star-citizen.toml"
	keyboardFile     = "devices/kb7/profiles/star-citizen.toml"
	padPart          = "displaypad-buttons.toml"
	statusLightsPart = "kb7-status-lights.toml"
)

type button struct {
	Position    int      `toml:"position"`
	Title       string   `toml:"title"`
	TitleSize   string   `toml:"title_size"`
	Color       string   `toml:"color"`
	Symbol      string   `toml:"symbol"`
	Picture     string   `toml:"picture"`
	Action      []string `toml:"action"`
	Plugin      string   `toml:"plugin"`
	PluginValue string   `toml:"plugin_value"`
	PluginText  string   `toml:"plugin_text"`
}

type padButtons struct {
	Button []button `toml:"button"`
}

type layer struct {
	Effect string   `toml:"effect"`
	Name   string   `toml:"name"`
	Color  string   `toml:"color"`
	Keys   []string `toml:"keys"`
}

type keyboard struct {
	Light struct {
		Layer []layer `toml:"layer"`
	} `toml:"light"`
}

type profile struct {
	Name    string         `toml:"name"`
	Program string         `toml:"program"`
	Devices map[string]int `toml:"devices"`
}

func read[T any](t *testing.T, path ...string) (decoded T) {
	t.Helper()
	file := filepath.Join(append([]string{repoRoot, "templates"}, path...)...)
	meta, err := toml.DecodeFile(file, &decoded)
	if err != nil {
		t.Fatal(err)
	}
	if left := meta.Undecoded(); len(left) > 0 {
		t.Fatalf("%s holds keys that the test does not know: %v", file, left)
	}
	return decoded
}

func readyFile[T any](t *testing.T, name string) T {
	t.Helper()
	return read[T](t, "ready", filepath.FromSlash(name))
}

func TestReadyProfileIsStarCitizen(t *testing.T) {
	got := readyFile[profile](t, profileFile)
	if got.Name != "Star Citizen" || got.Program != "StarCitizen.exe" {
		t.Errorf("name %q, program %q", got.Name, got.Program)
	}
	if len(got.Devices) != 0 {
		t.Errorf("claims %v, where the player may have another profile", got.Devices)
	}
}

func TestReadyHoldsNothingElse(t *testing.T) {
	var got []string
	root := filepath.Join(repoRoot, "templates", "ready")
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			relative, err := filepath.Rel(root, path)
			got = append(got, filepath.ToSlash(relative))
			return err
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	want := []string{padFile, keyboardFile, profileFile}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("templates/ready holds %q, want %q: the build adds the pictures and symbols", got, want)
	}
}

func TestDisplayPadButtons(t *testing.T) {
	hello := catalog.New(texts.English()).Hello(nil)
	var values, actions []string
	for _, v := range hello.Values {
		values = append(values, v.ID)
	}
	for _, a := range hello.Actions {
		actions = append(actions, "plugin "+pluginID+" "+a.ID)
	}
	var positions []int
	for _, b := range readyFile[padButtons](t, padFile).Button {
		positions = append(positions, b.Position)
		if b.Plugin != "" && (b.Plugin != pluginID || !slices.Contains(values, b.PluginValue)) {
			t.Errorf("position %d shows %q of %q", b.Position, b.PluginValue, b.Plugin)
		}
		for _, step := range b.Action {
			if !slices.Contains(actions, step) {
				t.Errorf("position %d runs %q", b.Position, step)
			}
		}
		wantsAsset(t, b.Position, b.Picture, "media/pictures/star-citizen/", "assets/pictures")
		wantsAsset(t, b.Position, b.Symbol, "media/symbols/star-citizen/", "assets/symbols")
	}
	slices.Sort(positions)
	if want := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}; !slices.Equal(positions, want) {
		t.Errorf("positions %v", positions)
	}
}

func wantsAsset(t *testing.T, position int, named, folder, assets string) {
	t.Helper()
	if named == "" {
		return
	}
	file, ok := strings.CutPrefix(named, folder)
	if !ok {
		t.Errorf("position %d names %q, not a file in %s", position, named, folder)
		return
	}
	if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(assets), file)); err != nil {
		t.Errorf("position %d names %q, which %s does not hold", position, named, assets)
	}
}

func TestDisplayPadShowsWhatIsWanted(t *testing.T) {
	type key struct{ shows, text, symbol, picture, action string }
	value := func(id, text, symbol string) key {
		return key{shows: id, text: text, symbol: "media/symbols/star-citizen/" + symbol + ".png"}
	}
	press := func(id string) key {
		return key{picture: "media/pictures/star-citizen/" + id + ".png", action: "plugin " + pluginID + " " + id}
	}
	want := map[int]key{
		0: value("shields", "Shields {value}", "shields"),
		1: value("hull", "Hull {value}", "hull"),
		2: value("fuel", "Fuel {value}", "fuel"),
		3: value("quantum_fuel", "QT fuel {value}", "quantum_fuel"),
		4: value("speed_or_eta", "{value}", "speed"),
		5: value("altitude", "Alt {value}", "altitude"),
		6: press("gear"), 7: press("lights"), 8: press("flight_ready"),
		9: press("quantum_mode"), 10: press("mining_mode"), 11: press("salvage_mode"),
	}
	got := map[int]key{}
	for _, b := range readyFile[padButtons](t, padFile).Button {
		got[b.Position] = key{b.PluginValue, b.PluginText, b.Symbol, b.Picture, strings.Join(b.Action, "; ")}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("buttons:\n%v\nwant:\n%v", got, want)
	}
}

func TestStatusLights(t *testing.T) {
	var signals []string
	for _, s := range catalog.New(texts.English()).Hello(nil).Signals {
		signals = append(signals, pluginID+"."+s.ID)
	}
	layers := readyFile[keyboard](t, keyboardFile).Light.Layer
	if len(layers) == 0 || layers[0].Effect != "static" || layers[0].Color != "#ffffff" || len(layers[0].Keys) != 0 {
		t.Fatalf("the lowest layer must light every key white: %+v", layers)
	}
	names, keys := map[string]bool{}, map[string]bool{}
	got := map[string]string{}
	for _, l := range layers[1:] {
		if l.Effect != "state" || !slices.Contains(signals, l.Name) || names[l.Name] {
			t.Errorf("layer %+v", l)
		}
		names[l.Name] = true
		for _, k := range l.Keys {
			if keys[k] {
				t.Errorf("key %s is used by two lights", k)
			}
			keys[k] = true
		}
		got[l.Name] = strings.Join(l.Keys, " ") + " " + l.Color
	}
	want := map[string]string{
		"star-citizen.gear":    "N #30E070",
		"star-citizen.shields": "O #00D0FF",
		"star-citizen.quantum": "B #A040FF",
		"star-citizen.warning": "M #FF2020",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("lights %v, want %v", got, want)
	}
}

func TestPartsHoldTheSameTables(t *testing.T) {
	pad := readyFile[padButtons](t, padFile)
	if part := read[padButtons](t, "parts", padPart); !reflect.DeepEqual(part, pad) {
		t.Errorf("parts/%s differs from the buttons in ready", padPart)
	}
	lights := readyFile[keyboard](t, keyboardFile).Light.Layer
	if part := read[keyboard](t, "parts", statusLightsPart).Light.Layer; len(lights) < 1 || !reflect.DeepEqual(part, lights[1:]) {
		t.Errorf("parts/%s differs from the status lights in ready", statusLightsPart)
	}
}
