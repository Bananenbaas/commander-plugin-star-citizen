package catalog_test

import (
	"fmt"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const (
	green  = "#30E070"
	orange = "#FF9000"
	red    = "#FF2020"
)

func TestFormats(t *testing.T) {
	type frame = *pb.TelemetryStreamResponse
	shields := func(f frame, n float64) { f.Vehicle.State.Shields.Level = float32(n) }
	hull := func(f frame, n float64) { f.Vehicle.State.Health = proto.Float32(float32(n)) }
	fuel := func(f frame, n float64) { f.Vehicle.State.Flight.Instruments.HydrogenFuel = float32(n) }
	quantumFuel := func(f frame, n float64) {
		f.Vehicle.State.Flight.Instruments.QuantumFuel = proto.Float32(float32(n))
	}
	speed := func(f frame, n float64) { f.Vehicle.State.Flight.Instruments.Speed = float32(n) }
	altitude := func(f frame, n float64) { f.Vehicle.State.Flight.Instruments.RadarAltitude = float32(n) }
	eta := func(f frame, n float64) {
		f.Vehicle.State.QuantumTravel = &pb.VehicleQuantumTravel{
			State:      pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING,
			EtaSeconds: proto.Float32(float32(n)),
		}
	}
	oxygen := func(f frame, n float64) { f.Actor.Vitals.Oxygen = &pb.Gauge{Current: float32(n), Max: 50} }
	hunger := func(f frame, n float64) { f.Actor.Vitals.Hunger = &pb.Gauge{Current: float32(n), Max: 50} }
	thirst := func(f frame, n float64) { f.Actor.Vitals.Thirst = &pb.Gauge{Current: float32(n), Max: 50} }
	bodyTemp := func(f frame, n float64) { f.Actor.Vitals.BodyTemperature.Current = float32(n) }
	credits := func(f frame, n float64) { f.Actor.State.UecBalance = int64(n) }
	crimeStat := func(f frame, n float64) { f.Actor.State.CrimeStat = uint32(n) }

	for _, tt := range []struct {
		id     string
		set    func(frame, float64)
		number float64
		text   string
		color  string
	}{
		{"shields", shields, 0.74, "74%", green},
		{"shields", shields, 0.496, "50%", green},
		{"shields", shields, 0.494, "49%", orange},
		{"shields", shields, 0.246, "25%", orange},
		{"shields", shields, 0.244, "24%", red},
		{"shields", shields, 0, "0%", red},
		{"shields", shields, 1, "100%", green},
		{"shields", shields, 1.2, "100%", green},
		{"shields", shields, -0.2, "0%", red},
		{"hull", hull, 0.31, "31%", orange},
		{"hull", hull, 0, "0%", red},
		{"fuel", fuel, 0.12, "12%", red},
		{"quantum_fuel", quantumFuel, 0.12, "12%", ""},
		{"quantum_fuel", quantumFuel, 0, "0%", ""},
		{"speed", speed, 123.4, "123 m/s", ""},
		{"speed", speed, 0.2, "0 m/s", ""},
		{"speed", speed, -0.2, "0 m/s", ""},
		{"speed", speed, 1250, "1250 m/s", ""},
		{"speed", speed, 9_999, "9999 m/s", ""},
		{"speed", speed, 9_999.6, "10 km/s", ""},
		{"speed", speed, 10_499, "10 km/s", ""},
		{"speed", speed, 10_500, "11 km/s", ""},
		{"speed", speed, 999_600, "1,000 km/s", ""},
		{"speed", speed, 60_000_000, "60,000 km/s", ""},
		{"speed", speed, 299_792_448, "299,792 km/s", ""},
		{"speed", speed, 299_792_512, "", ""},
		{"speed", speed, -5, "", ""},
		{"altitude", altitude, 850.4, "850 m", ""},
		{"altitude", altitude, -0.2, "0 m", ""},
		{"altitude", altitude, 9_999, "9999 m", ""},
		{"altitude", altitude, 9_999.6, "10.0 km", ""},
		{"altitude", altitude, 12_400, "12.4 km", ""},
		{"altitude", altitude, 999_900, "999.9 km", ""},
		{"altitude", altitude, 999_990, "1000.0 km", ""},
		{"altitude", altitude, 1_000_000, "", ""},
		{"altitude", altitude, -5, "", ""},
		{"quantum_eta", eta, 75, "1:15", ""},
		{"quantum_eta", eta, 5.2, "0:05", ""},
		{"quantum_eta", eta, 59.6, "1:00", ""},
		{"quantum_eta", eta, 5999, "99:59", ""},
		{"quantum_eta", eta, 6000, "", ""},
		{"quantum_eta", eta, -5, "", ""},
		{"oxygen", oxygen, 20, "40%", orange},
		{"hunger", hunger, 20, "40%", ""},
		{"thirst", thirst, 10, "20%", ""},
		{"body_temp", bodyTemp, 36.6, "37 °C", ""},
		{"body_temp", bodyTemp, 0, "0 °C", ""},
		{"body_temp", bodyTemp, -5, "", ""},
		{"body_temp", bodyTemp, 101, "", ""},
		{"credits", credits, 1, "1", ""},
		{"credits", credits, 999, "999", ""},
		{"credits", credits, 1_000, "1,000", ""},
		{"credits", credits, 1_234_567, "1,234,567", ""},
		{"credits", credits, 1_000_000_007, "1,000,000,007", ""},
		{"credits", credits, 999_999_999_999, "999,999,999,999", ""},
		{"credits", credits, 1e12, "", ""},
		{"crimestat", crimeStat, 0, "0", ""},
		{"crimestat", crimeStat, 5, "5", ""},
		{"crimestat", crimeStat, 9, "9", ""},
		{"crimestat", crimeStat, 10, "", ""},
	} {
		t.Run(fmt.Sprint(tt.id, " ", tt.number), func(t *testing.T) {
			f := frametest.Pilot()
			tt.set(f, tt.number)
			b := newBoard(t)
			b.frame(f)
			if got := b.values[tt.id]; got.Text != tt.text || got.Color != tt.color {
				t.Errorf("%s of %v = %q %s, want %q %s", tt.id, tt.number, got.Text, got.Color, tt.text, tt.color)
			}
		})
	}
}

func TestCredits(t *testing.T) {
	f := frametest.OnFoot()
	f.Actor.State.UecBalance = 0
	b := newBoard(t)
	b.frame(f)
	b.wantText("credits", "")
}

// An injury lowers the maximum too, so the health shown is not a part of it.
func TestHealth(t *testing.T) {
	for _, tt := range []struct {
		current, max float32
		text, color  string
	}{
		{100, 100, "100%", green},
		{95, 95, "95%", green},
		{40, 40, "40%", orange},
		{20, 95, "20%", red},
		{120, 120, "100%", green},
		{50, 0, "", ""},
	} {
		t.Run(fmt.Sprintf("%v of %v", tt.current, tt.max), func(t *testing.T) {
			f := frametest.OnFoot()
			f.Actor.Vitals.Health = &pb.Gauge{Current: tt.current, Max: tt.max}
			b := newBoard(t)
			b.frame(f)
			b.wantValue("health", tt.text, tt.color)
		})
	}
}

func TestShipName(t *testing.T) {
	for _, tt := range []struct{ name, class, want string }{
		{"Prospector", "MISC_Prospector", "Prospector"},
		{"MISC_Prospector", "MISC_Prospector", "Prospector"},
		{"MISC_Prospector_877602860529", "MISC_Prospector", "Prospector"},
		{"MISC_Prospector_877602860529", "MISC_Prospector_877602860529", "Prospector"},
		{"RSI_Aurora_MR", "RSI_Aurora_MR", "Aurora MR"},
		{"RSI_Aurora_MR_12", "RSI_Aurora_MR", "Aurora MR"},
		{"RSI Aurora Mk I MR", "RSI_Aurora_MR", "RSI Aurora Mk I MR"},
		{"MISC_Prospector_X1", "MISC_Prospector", "MISC_Prospector_X1"},
		{"MISC_Prospector_", "MISC_Prospector", "MISC_Prospector_"},
		{"MISC_Prospectors", "MISC_Prospector", "MISC_Prospectors"},
		{"Prospector", "Prospector", "Prospector"},
		{"MISC_", "MISC_", "MISC"},
		{"Prospector_877602860529", "Prospector", "Prospector"},
		{"_42", "", "_42"},
		{"", "MISC_Prospector", ""},
		{"", "", ""},
	} {
		t.Run(fmt.Sprintf("%q of class %q", tt.name, tt.class), func(t *testing.T) {
			f := frametest.Pilot()
			f.Vehicle.State.Name, f.Vehicle.State.ClassName = tt.name, tt.class
			b := newBoard(t)
			b.frame(f)
			if got := b.values["ship"].Text; got != tt.want {
				t.Errorf("name %q, class %q: ship = %q, want %q", tt.name, tt.class, got, tt.want)
			}
		})
	}
}

// Texts of the game are made ready before they are compared, so that a
// difference nobody can see is not sent.
func TestGameTexts(t *testing.T) {
	long := strings.Repeat("é", 64)
	for _, tt := range []struct{ name, text, want string }{
		{"plain", "Plain", "Plain"},
		{"spaces around", "  two  words \r\n", "two  words"},
		{"control characters", "a\x00b\tc\x1b[31m\u0085d", "abc[31md"},
		{"invalid bytes", "broken \xff\xfe text", "broken  text"},
		{"just short enough", long, long},
		{"one too long", long + "x", long},
		{"one too long after a control character", "\x01" + long + "x", long},
		{"only the end is visible", strings.Repeat("\n", 1000) + "end", "end"},
		{"huge", strings.Repeat("a", 1<<20), strings.Repeat("a", 64)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := frametest.Pilot()
			f.Vehicle.State.Name = tt.text
			hierarchy := f.Actor.State.Location.Hierarchy
			hierarchy[len(hierarchy)-1].DisplayName = tt.text
			f.Actor.State.TrackedContract.Details.CurrentObjective.Text = tt.text
			b := newBoard(t)
			b.frame(f)
			for _, id := range []string{"ship", "location", "objective"} {
				b.wantText(id, tt.want)
			}
		})
	}
}

func TestInvisibleDifferenceIsNotSent(t *testing.T) {
	long := strings.Repeat("é", 64)
	inPlace := func(name string) *pb.TelemetryStreamResponse {
		f := frametest.OnFoot()
		hierarchy := f.Actor.State.Location.Hierarchy
		hierarchy[len(hierarchy)-1].DisplayName = name
		return f
	}
	b := newBoard(t)
	b.settle(inPlace(long + " and more"))
	if ch := b.frame(inPlace(long + " and something else")); !ch.Empty() {
		t.Errorf("change = %+v, want nothing", ch)
	}
}
