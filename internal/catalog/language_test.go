package catalog_test

import (
	"maps"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

func anotherLanguage() *texts.Texts {
	other := *texts.English()
	other.Words = maps.Clone(other.Words)
	maps.Copy(other.Words, map[texts.Word]string{
		texts.DecimalPoint:           ",",
		texts.ThousandsSeparator:     ".",
		texts.Percent:                "{number} %",
		texts.Degrees:                "{number} deg",
		texts.Quantity:               "{unit} {number}",
		texts.Negative:               "minus {number}",
		texts.PartOfTotal:            "{total} ({part})",
		texts.PlaceInPlace:           "{inner} < {outer}",
		texts.MinutesAndSeconds:      "{minutes}m{seconds}",
		texts.HoursMinutesAndSeconds: "{hours}h{minutes}m{seconds}",
		texts.TimeOfDay:              "{hours}.{minutes}",
		texts.UTCTime:                "UTC {time}",
		texts.DateAndTime:            "{month} {day}, {year} {time}",
		texts.QuantumTimeLeft:        "{time} QT",
	})
	return &other
}

func TestAnotherLanguageHasItsOwnOrderAndSeparators(t *testing.T) {
	show := func(f frame) *board {
		b := newBoard(t)
		b.c = catalog.New(anotherLanguage())
		b.settle(f)
		return b
	}
	b := show(frametest.Full())
	for id, want := range map[string]string{
		"shields":              "85 %",
		"quantum_fuel":         "64 %",
		"packet_loss":          "0,4 %",
		"ff_gunfire":           "60 %",
		"heading":              "247 deg",
		"speed":                "m/s 163",
		"speed_or_eta":         "1m24 QT",
		"quantum_eta":          "1m24",
		"altitude_sea_level":   "km 12,4",
		"quantum_distance":     "Gm 12,35",
		"g_force":              "G 1,2",
		"radiation":            "0,250",
		"pressure":             "hPa 1013",
		"network_received":     "Mbps 1,3",
		"credits":              "1.234.567",
		"weapons_ready":        "4 (4)",
		"objectives_completed": "5 (2)",
		"location_path":        "Lorville < Hurston < Stanton",
		"contract_time_left":   "14m32",
		"universe_time":        "Dec 24, 2956 14.05",
		"server_time":          "UTC 14.05",
	} {
		b.wantText(id, want)
	}

	f := frametest.Full()
	f.Actor.Environment.ExternalTemperature = -180
	f.Vehicle.State.Flight.Instruments.VerticalSpeedIndicator = -12
	f.Vehicle.State.Flight.Instruments.Altitude = proto.Float32(-85)
	f.Vehicle.State.Flight.Instruments.GMeter.Current = -2.5
	f.Vehicle.State.Flight.Instruments.Speed = 60_000_000
	f.Vehicle.State.QuantumTravel.State = pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_ALIGNING
	f.Actor.State.TrackedContract.Details.EndsAtUnixMs = proto.Int64(f.Header.GameTimeUnixMs + 3_661_000)
	b = show(f)
	for id, want := range map[string]string{
		"external_temp":      "°C minus 180",
		"vertical_speed":     "m/s minus 12",
		"altitude_sea_level": "m minus 85",
		"g_force":            "G minus 2,5",
		"speed_or_eta":       "km/s 60.000",
		"contract_time_left": "1h01m01",
	} {
		b.wantText(id, want)
	}
}
