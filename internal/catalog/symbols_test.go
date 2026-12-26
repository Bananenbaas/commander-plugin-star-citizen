package catalog_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const shippedSymbols = "../../assets/symbols"

type look struct{ id, text, symbol string }

func everyLook(t *testing.T) map[look]bool {
	t.Helper()
	looks := map[look]bool{}
	see := func(f frame) {
		for id, v := range shownFor(t, f).values {
			looks[look{id, v.Text, v.Symbol}] = true
		}
	}
	everyField(frametest.Full(), func(path string, _ protoreflect.Message, field protoreflect.FieldDescriptor) {
		if field.IsList() {
			return
		}
		var states []protoreflect.Value
		switch field.Kind() {
		case protoreflect.BoolKind:
			states = []protoreflect.Value{protoreflect.ValueOfBool(false), protoreflect.ValueOfBool(true)}
		case protoreflect.EnumKind:
			for i := range field.Enum().Values().Len() {
				states = append(states, protoreflect.ValueOfEnum(field.Enum().Values().Get(i).Number()))
			}
		}
		for _, state := range states {
			f := frametest.Full()
			in, field := fieldAt(f, path)
			in.Set(field, state)
			see(f)
		}
	})
	for state := range 8 {
		f := frametest.FullWithEightWeapons()
		for _, w := range f.Weapons.Weapons {
			w.IsPowered, w.ReadyToFire, w.ContainedInPreset = state&1 != 0, state&2 != 0, state&4 != 0
		}
		see(f)
	}
	for _, level := range []float32{1, 0.3, 0.1} {
		see(shielded(inSCM, level))
	}
	see(shielded(inNAV, 1))
	see(frametest.Menu())
	return looks
}

const (
	inSCM = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_SCM
	inNAV = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION
)

func shielded(mode pb.VehicleMasterMode, level float32) frame {
	f := frametest.Full()
	f.Vehicle.State.MasterMode.Mode = mode
	f.Vehicle.State.Shields.Level = level
	return f
}

func symbolFiles(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(shippedSymbols, "*.png"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no symbols: %v", err)
	}
	names := map[string]bool{}
	for _, file := range files {
		names[strings.TrimSuffix(filepath.Base(file), ".png")] = true
	}
	return names
}

func TestEverySymbolThatIsSentIsShipped(t *testing.T) {
	files, sent := symbolFiles(t), map[string]bool{}
	for l := range everyLook(t) {
		if l.symbol == "" {
			continue
		}
		sent[l.symbol] = true
		if !files[l.symbol] || !files[l.id] {
			t.Errorf("%s sends %s: that file is there: %v, and the one of the value: %v", l.id, l.symbol, files[l.symbol], files[l.id])
		}
		if l.text == "" {
			t.Errorf("%s sends %s without a text", l.id, l.symbol)
		}
	}
	for name := range files {
		if strings.Contains(name, "-") && !sent[name] {
			t.Errorf("%s is never sent", name)
		}
	}
	t.Logf("%d symbols of states", len(sent))
}

func TestTheSymbolIsThatOfTheState(t *testing.T) {
	files := symbolFiles(t)
	for l := range everyLook(t) {
		if l.id == "shields" {
			continue
		}
		want := l.id + "-" + strings.ReplaceAll(strings.ToLower(l.text), " ", "_")
		if !files[want] {
			want = ""
		}
		if l.symbol != want {
			t.Errorf("%s with the text %q sends the symbol %q, want %q", l.id, l.text, l.symbol, want)
		}
	}
}

func TestWarningsAnswersAndWeaponsHaveASymbolPerState(t *testing.T) {
	files := symbolFiles(t)
	missing := func(id string, states ...string) {
		for _, state := range states {
			if !files[id+"-"+state] {
				t.Errorf("%s-%s has no symbol", id, state)
			}
		}
	}
	for id, v := range texts.English().Values {
		switch strings.Join(v.Examples, "/") {
		case "None/Minor/Major/No power":
			missing(id, "none", "minor", "major", "no_power")
		case "Yes/No":
			missing(id, "yes", "no")
		case "Ready/Not ready/No power":
			missing(id, "ready", "not_ready", "no_power")
		}
	}
}

func TestTheShieldSymbolFollowsTheLevel(t *testing.T) {
	for _, tt := range []struct {
		mode  pb.VehicleMasterMode
		level float32
		want  string
	}{
		{inSCM, 1, "shields-high"}, {inSCM, 0.5, "shields-high"}, {inSCM, 0.49, "shields-half"}, {inSCM, 0.25, "shields-half"},
		{inSCM, 0.24, "shields-low"}, {inSCM, 0, "shields-low"}, {inNAV, 1, "shields-off"},
	} {
		b := shownFor(t, shielded(tt.mode, tt.level))
		if got := b.values["shields"].Symbol; got != tt.want {
			t.Errorf("shields at %v in %v send %q, want %q", tt.level, tt.mode, got, tt.want)
		}
	}
}

func TestAChangeOfTheStateSendsItsSymbolAgain(t *testing.T) {
	b := newBoard(t)
	b.settle(frametest.Pilot())
	f := frametest.Pilot()
	f.Vehicle.State.Flight.State.Gear = pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTING.Enum()
	var sent []string
	for _, v := range b.frame(f).Values {
		sent = append(sent, v.ID+" "+v.Text+" "+v.Symbol)
	}
	if want := []string{"gear Retracting gear-retracting"}; !slices.Equal(sent, want) {
		t.Errorf("sent %q, want %q", sent, want)
	}
}

func TestSymbolsAreNotTooLargeForCommander(t *testing.T) {
	const mostBytes = 1 << 20
	for name := range symbolFiles(t) {
		info, err := os.Stat(filepath.Join(shippedSymbols, name+".png"))
		if err != nil || info.Size() > mostBytes {
			t.Errorf("%s: %v, %v", name, info, err)
		}
	}
}
