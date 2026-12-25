package catalog_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

type frame = *pb.TelemetryStreamResponse

func shownFor(t *testing.T, f frame) *board {
	t.Helper()
	b := newBoard(t)
	b.settle(f)
	return b
}

func TestEveryValueLooksLikeItsExample(t *testing.T) {
	b := shownFor(t, frametest.FullWithEightWeapons())
	b.values["weapons_ready"] = shownFor(t, frametest.Full()).values["weapons_ready"]
	for id, text := range texts.English().Values {
		got := b.values[id].Text
		alternatives := strings.FieldsFunc(text.Example, func(r rune) bool { return r == ',' })
		for i := range alternatives {
			alternatives[i] = strings.TrimSpace(alternatives[i])
		}
		alternatives = append(alternatives, strings.Split(text.Example, " or ")...)
		if got == "" || got != text.Example && !slices.Contains(alternatives, got) {
			t.Errorf("value %s = %q, the example is %q", id, got, text.Example)
		}
	}
}

func TestStateWords(t *testing.T) {
	type (
		deployment = pb.VehicleComponentDeploymentState
		lamp       = pb.VehicleAnnunciator_AnnunciatorState
	)
	flight := func(f frame) *pb.VehicleFlight { return f.Vehicle.State.Flight }
	panel := func(f frame) *pb.VehicleAnnunciator { return f.Vehicle.State.Annunciators }
	firstWeapon := func(f frame) *pb.WeaponState { return f.Weapons.Weapons[0] }
	for _, tt := range []struct {
		id   string
		set  func(f frame, state int32)
		want string
	}{
		{"gear", func(f frame, n int32) { flight(f).State.Gear = deployment(n).Enum() }, "|Retracted|Deploying|Deployed|Retracting|"},
		{"vtol", func(f frame, n int32) { flight(f).State.Vtol = deployment(n).Enum() }, "|Retracted|Deploying|Deployed|Retracting|"},
		{"transformation", func(f frame, n int32) { flight(f).State.Transformation = deployment(n).Enum() }, "|Retracted|Deploying|Deployed|Retracting|"},
		{"landed", func(f frame, n int32) { flight(f).State.IsLanded = n == 1 }, "Flying|Landed"},
		{"doors", func(f frame, n int32) { f.Vehicle.State.Doors.OpenState = pb.VehicleDoorState_DoorOpenState(n) }, "|Open|Closed|"},
		{"door_locks", func(f frame, n int32) { f.Vehicle.State.Doors.LockState = pb.VehicleDoorState_DoorLockState(n) }, "|Unlocked|Locked|"},
		{"vehicle_type", func(f frame, n int32) { f.Vehicle.State.Type = pb.VehicleType(n) }, "|Spaceship|Ground|Gravlev|Boat|"},
		{"lights", func(f frame, n int32) { f.Vehicle.State.LightsEnabled = n == 1 }, "Off|On"},
		{"master_mode", func(f frame, n int32) { f.Vehicle.State.MasterMode.Mode = pb.VehicleMasterMode(n) }, "|NAV|SCM|Stealth|"},
		{"master_mode_spool", func(f frame, n int32) { f.Vehicle.State.MasterMode.Spooled = n == 1 }, "Spooling|Ready"},
		{"quantum_travel", func(f frame, n int32) { f.Vehicle.State.QuantumTravel.State = pb.QuantumTravelState(n) }, "|Off|Ready|Aligning|Traveling|Cooldown|"},
		{"missile_warning", func(f frame, n int32) { panel(f).Misl = lamp(n) }, "|None|No power|Minor|Minor|Major|Major|"},
		{"cooling_warning", func(f frame, n int32) { panel(f).Cool = lamp(n) }, "|None|No power|Minor|Minor|Major|Major|"},
		{"operator_mode", func(f frame, n int32) { f.Actor.State.OperatorMode = pb.ActorOperatorMode(n).Enum() },
			"|Off|Flight|Guns|Turret|Missiles|Scanning|Mining|Quantum|Refuel||Salvage|"},
		{"crew_role", func(f frame, n int32) { f.Actor.State.CrewRole = pb.ActorCrewRole(n) }, "|Pilot|Gunner|Crew|"},
		{"movement", func(f frame, n int32) { f.Actor.State.Locomotion = pb.ActorLocomotionState(n) }, "|On foot|EVA|Seated|"},
		{"intoxication", func(f frame, n int32) { f.Actor.Vitals.IntoxicationLevel = n - 1 }, "|Sober|Mild|Intoxicated|Overdosed|"},
		{"player_event", func(f frame, n int32) { f.Events.Events[0].Type = pb.GameEvent_GameEventType(n) },
			"|Spawned|Died|Entered seat|Left seat|Respawned|Downed|"},
		{"pause_menu", func(f frame, n int32) { f.Game.MenuOpen = n == 1 }, "Closed|Open"},
		{"armistice", func(f frame, n int32) { f.Actor.State.Location.ArmisticeZone = n == 1 }, "No|Yes"},
		{"gimbals", func(f frame, n int32) { f.Weapons.Settings.GimbalsLocked = n == 1 }, "Unlocked|Locked"},
		{"boost_critical", func(f frame, n int32) { flight(f).Instruments.Boost.Critical = n == 1 }, "No|Yes"},
		{"light_amplification", func(f frame, n int32) { flight(f).Settings.FlightLightAmplification = n == 1 }, "Off|On"},
		{"light_amplification", func(f frame, n int32) {
			flight(f).Settings.FlightLightAmplification = n == 0
			f.Turret = &pb.TurretFrame{LightAmplification: n == 1}
		}, "Off|On"},
		{"decoupled", func(f frame, n int32) {
			flight(f).Settings.IfcsCoupled = &pb.Availability{Enabled: n&1 != 0, Active: n&2 != 0}
		}, "|On||Off"},
		{"g_safe", func(f frame, n int32) {
			flight(f).Settings.IfcsGSafe = &pb.Availability{Enabled: n&1 != 0, Active: n&2 != 0}
		}, "|Off||On"},
		{"weapon_1_status", func(f frame, n int32) {
			firstWeapon(f).IsPowered, firstWeapon(f).ReadyToFire = n&1 != 0, n&2 != 0
		}, "No power|Not ready|No power|Ready"},
		{"weapon_1_in_preset", func(f frame, n int32) { firstWeapon(f).ContainedInPreset = n == 1 }, "No|Yes"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			for n, want := range strings.Split(tt.want, "|") {
				f := frametest.Full()
				tt.set(f, int32(n))
				shownFor(t, f).wantText(tt.id, want)
			}
		})
	}
}

func TestNumberForms(t *testing.T) {
	instruments := func(f frame) *pb.VehicleFlightInstruments { return f.Vehicle.State.Flight.Instruments }
	verticalSpeed := func(f frame, n float64) { instruments(f).VerticalSpeedIndicator = float32(n) }
	seaLevel := func(f frame, n float64) { instruments(f).Altitude = proto.Float32(float32(n)) }
	heading := func(f frame, n float64) { instruments(f).Heading = float32(n) }
	gForce := func(f frame, n float64) { instruments(f).GMeter = &pb.Gauge{Current: float32(n)} }
	density := func(f frame, n float64) { instruments(f).AtmosphericDensity = float32(n) }
	distance := func(f frame, n float64) { f.Vehicle.State.QuantumTravel.RemainingDistanceM = &n }
	outside := func(f frame, n float64) { f.Actor.Environment.ExternalTemperature = float32(n) }
	pressure := func(f frame, n float64) { f.Actor.Vitals.Pressure = float32(n) }
	timeLeft := func(f frame, seconds float64) {
		f.Actor.State.TrackedContract.Details.EndsAtUnixMs = proto.Int64(f.Header.GameTimeUnixMs + int64(seconds*1000))
	}
	objectives := func(f frame, n float64) { f.Actor.State.TrackedContract.Details.ObjectivesCompleted = uint32(n) }
	received := func(f frame, n float64) { f.Game.Debug.Network.BitsPerSecondIn = uint32(n) }
	loss := func(f frame, n float64) { f.Game.Debug.Network.PacketLossPercent = float32(n) }
	gunfire := func(f frame, n float64) { f.ForceFeedback.Gunfire = float32(n) }
	preset := func(f frame, n float64) { f.Weapons.PresetIndex = uint32(n) }
	decoys := func(f frame, n float64) { f.Weapons.Countermeasures[0].Amount = uint32(n) }
	serverTime := func(f frame, n float64) { f.Header.GameTimeUnixMs = int64(n) }
	universeTime := func(f frame, n float64) { f.Game.Debug.UniverseTimeUnixMs = int64(n) }
	const minute = 60_000
	for _, tt := range []struct {
		id     string
		set    func(frame, float64)
		number float64
		want   string
	}{
		{"vertical_speed", verticalSpeed, -12.4, "-12 m/s"},
		{"vertical_speed", verticalSpeed, -0.4, "0 m/s"},
		{"vertical_speed", verticalSpeed, -12_000, "-12 km/s"},
		{"altitude_sea_level", seaLevel, -85, "-85 m"},
		{"altitude_sea_level", seaLevel, 9_999, "9999 m"},
		{"altitude_sea_level", seaLevel, 1_500_000, "1500.0 km"},
		{"altitude_sea_level", seaLevel, 1e9, ""},
		{"altitude_sea_level", seaLevel, -1e9, ""},
		{"heading", heading, 0, "0°"},
		{"heading", heading, 359.4, "359°"},
		{"heading", heading, 359.6, "0°"},
		{"heading", heading, 360, "0°"},
		{"heading", heading, 361, ""},
		{"heading", heading, -1, ""},
		{"g_force", gForce, 0, "0.0 G"},
		{"g_force", gForce, -0.04, "0.0 G"},
		{"g_force", gForce, -2.55, "-2.5 G"},
		{"g_force", gForce, 5000, ""},
		{"atmospheric_density", density, 0, "0.000 kg/m³"},
		{"quantum_distance", distance, 0, "0 km"},
		{"quantum_distance", distance, 850_400, "850 km"},
		{"quantum_distance", distance, 999_600, "1.0 Mm"},
		{"quantum_distance", distance, 850_120_000, "850.1 Mm"},
		{"quantum_distance", distance, 999_960_000, "1.00 Gm"},
		{"quantum_distance", distance, 2e12, ""},
		{"external_temp", outside, -180.2, "-180 °C"},
		{"external_temp", outside, -0.3, "0 °C"},
		{"external_temp", outside, -300, ""},
		{"pressure", pressure, 0, "0 hPa"},
		{"contract_time_left", timeLeft, 0, "0:00"},
		{"contract_time_left", timeLeft, 59.9, "0:59"},
		{"contract_time_left", timeLeft, 3_600, "1:00:00"},
		{"contract_time_left", timeLeft, 90_061, "25:01:01"},
		{"contract_time_left", timeLeft, -5, ""},
		{"contract_time_left", timeLeft, 1e8, ""},
		{"objectives_completed", objectives, 5, "5/5"},
		{"objectives_completed", objectives, 6, ""},
		{"network_received", received, 0, "0 kbps"},
		{"network_received", received, 999_600, "1.0 Mbps"},
		{"network_received", received, 4_294_967_295, "4295.0 Mbps"},
		{"packet_loss", loss, 100, "100.0%"},
		{"packet_loss", loss, 101, ""},
		{"ff_gunfire", gunfire, 0.61, "60%"},
		{"ff_gunfire", gunfire, 0.63, "65%"},
		{"ff_gunfire", gunfire, 7, "100%"},
		{"weapon_preset_number", preset, 3, "4"},
		{"weapon_preset_number", preset, math.MaxUint32, ""},
		{"decoys", decoys, 0, "24"},
		{"decoys", decoys, math.MaxUint32, ""},
		{"server_time", serverTime, 0, ""},
		{"server_time", serverTime, 23*60*minute + 59*minute, "23:59 UTC"},
		{"universe_time", universeTime, 0, ""},
		{"universe_time", universeTime, minute, "1 Jan 1970, 00:01"},
		{"universe_time", universeTime, 1e18, ""},
	} {
		t.Run(fmt.Sprint(tt.id, " ", tt.number), func(t *testing.T) {
			f := frametest.Full()
			tt.set(f, tt.number)
			shownFor(t, f).wantText(tt.id, tt.want)
		})
	}
}

func TestShieldsPerSideFollowTheLayout(t *testing.T) {
	for _, tt := range []struct {
		faces []float32
		want  [4]string
	}{
		{[]float32{0.9, 0.4, 0.2, 0}, [4]string{"90%#30E070", "40%#FF9000", "20%#FF2020", "0%#FF2020"}},
		{[]float32{0.9, 0.4}, [4]string{"90%#30E070", "40%#FF9000"}},
		{[]float32{0.9}, [4]string{}},
		{[]float32{0.9, 0.4, 0.2}, [4]string{}},
		{nil, [4]string{}},
	} {
		for _, isNAV := range []bool{false, true} {
			f := frametest.Full()
			f.Vehicle.State.Shields.Faces = tt.faces
			if isNAV {
				f.Vehicle.State.MasterMode.Mode = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION
			}
			b := shownFor(t, f)
			for i, side := range []string{"front", "back", "left", "right"} {
				want := tt.want[i]
				if isNAV && want != "" {
					want = "off#8A93A0"
				}
				if got := b.values["shield_"+side]; got.Text+got.Color != want {
					t.Errorf("%d faces, NAV %v: %s = %+v, want %q", len(tt.faces), isNAV, side, got, want)
				}
			}
		}
	}
}

func TestTechnicalNamesBecomeReadable(t *testing.T) {
	for name, want := range map[string]string{
		"Pilot Seat":                               "Pilot Seat",
		"CF-227 Badger Laser Repeater":             "CF-227 Badger Laser Repeater",
		"MISC_Prospector_SCItem_Seat_877602860569": "Prospector SCItem Seat",
		"KLWE_LaserRepeater_S1_877602860581":       "LaserRepeater S1",
		"Seat_Pilot":                               "Seat Pilot",
		"Turret_Seat_2":                            "Turret Seat 2",
		"Copilot":                                  "Copilot",
		"MISC_877602860569":                        "",
		"MISC_Starfarer_Gemini_SCItem_Seat_Remote_Turret_Upper_Left_877602860569": "Starfarer Gemini SCItem Seat Remote Turret Upper Left",
		"MISC_" + strings.Repeat("Seat_", 20) + "877602860569":                    strings.TrimSpace(strings.Repeat("Seat ", 13))[:64],
		"877602860569": "",
		"_":            "",
		"":             "",
		" \n":          "",
	} {
		f := frametest.Full()
		f.Actor.State.SeatName = name
		f.Weapons.Weapons[0].Name = name
		b := shownFor(t, f)
		b.wantText("seat_name", want)
		b.wantText("weapon_1_name", want)
	}
}

func TestOnlyTheStartOfARawNameIsRead(t *testing.T) {
	raw, readable := strings.Repeat("a_", 32), strings.TrimSpace(strings.Repeat("a ", 32))
	for length, want := range map[int]string{254: raw, 256: readable} {
		start := strings.Repeat("a_", length/2)
		f := frametest.Full()
		f.Vehicle.State.Name, f.Vehicle.State.ClassName = start+"end", start
		f.Actor.State.SeatName = start + " end"
		f.Weapons.Weapons[0].Name = start + " end"
		b := shownFor(t, f)
		for _, id := range []string{"ship", "seat_name", "weapon_1_name"} {
			b.wantText(id, want)
		}
	}
}

func TestGameTextsThatAreMadeOfParts(t *testing.T) {
	places := func(names ...string) func(frame) {
		return func(f frame) {
			f.Actor.State.Location.Hierarchy = nil
			for _, name := range names {
				f.Actor.State.Location.Hierarchy = append(f.Actor.State.Location.Hierarchy, &pb.LocationName{DisplayName: name})
			}
		}
	}
	mode := func(id string) func(frame) { return func(f frame) { f.Game.GameMode = id } }
	shard := func(name, id *string) func(frame) {
		return func(f frame) { f.Game.Debug.ShardName, f.Game.Debug.ShardId = name, id }
	}
	long := strings.Repeat("a", 60)
	for _, tt := range []struct {
		id   string
		set  func(frame)
		want string
	}{
		{"location_path", places("Stanton"), "Stanton"},
		{"location_path", places("Stanton", "", "\n", "Lorville"), "Stanton, Lorville"},
		{"location_path", places(long, "Hurston"), long + ", Hu"},
		{"location_path", places(), ""},
		{"star_system", places("Pyro", "Ruin"), "Pyro"},
		{"game_mode", mode("SC_Default"), "Persistent Universe"},
		{"game_mode", mode("EA_Duel"), "Duel"},
		{"game_mode", mode("EA_Team_Elimination"), "EA Team Elimination"},
		{"game_mode", mode(""), ""},
		{"shard", shard(nil, proto.String("pub_1")), "pub_1"},
		{"shard", shard(proto.String(" "), proto.String("pub_1")), "pub_1"},
		{"shard", shard(nil, nil), ""},
		{"weapons_ready", func(f frame) { f.Weapons.Weapons[1].ReadyToFire = false }, "3/4"},
		{"weapons_ready", func(f frame) { f.Weapons.Weapons = nil }, ""},
		{"noise", func(f frame) { f.Weapons.Countermeasures = f.Weapons.Countermeasures[:1] }, ""},
	} {
		f := frametest.Full()
		tt.set(f)
		shownFor(t, f).wantText(tt.id, tt.want)
	}
}

func TestANinthWeaponOnlyCounts(t *testing.T) {
	f := frametest.FullWithEightWeapons()
	f.Weapons.Weapons = append(f.Weapons.Weapons, &pb.WeaponState{Name: "Ninth"})
	b := shownFor(t, f)
	b.wantText("weapons_ready", "8/9")
	b.wantText("weapon_8_name", "CF-227 Badger Laser Repeater")
}

func TestWeaponsAndForceFeedbackNeedASeat(t *testing.T) {
	f := frametest.Full()
	f.Actor.State.Locomotion = onFoot
	b := shownFor(t, f)
	for _, row := range strings.Fields(weaponRows + feedbackRows) {
		b.wantText(strings.TrimPrefix(row, "value:"), "")
	}
}

func TestLastPlayerEvent(t *testing.T) {
	quiet := frametest.OnFoot()
	b := newBoard(t)
	b.frame(quiet)
	b.wantText("player_event", "")
	b.frame(withEvents(frametest.OnFoot(), downedEvent, deadEvent))
	b.wantText("player_event", "Died")
	b.frame(quiet)
	b.wantText("player_event", "Died")
	b.frame(withEvents(frametest.OnFoot(), respawnEvent, 0, 99))
	b.wantText("player_event", "Respawned")
	b.frame(frametest.Loading())
	b.wantText("player_event", "Respawned")
	b.link(catalog.LinkStale)
	b.wantText("player_event", "")
	b.link(catalog.LinkConnected)
	b.frame(quiet)
	b.wantText("player_event", "Respawned")
	b.link(catalog.LinkOffline)
	b.wantText("player_event", "")
	b.link(catalog.LinkConnected)
	b.frame(quiet)
	b.wantText("player_event", "")
}

func TestContractDetailsAreKeptPerRevision(t *testing.T) {
	b := newBoard(t)
	b.frame(frametest.Full())
	later := frametest.Full()
	later.Actor.State.TrackedContract.Details = nil
	later.Header.GameTimeUnixMs += (4 * time.Minute).Milliseconds()
	b.frame(later)
	for id, want := range map[string]string{
		"contract": "Cargo Haul", "contract_giver": "Covalex", "objectives_completed": "2/5", "contract_time_left": "10:32",
	} {
		b.wantText(id, want)
	}
	untracked := frametest.Full()
	untracked.Actor.State.TrackedContract = nil
	b.frame(untracked)
	for _, row := range strings.Fields(contractRows) {
		b.wantText(strings.TrimPrefix(row, "value:"), "")
	}
}

func TestOnlyTechnicalValuesAndForceFeedbackAreSlow(t *testing.T) {
	ch := newBoard(t).frame(frametest.FullWithEightWeapons())
	var slow []string
	for _, v := range ch.SlowValues {
		slow = append(slow, v.ID)
	}
	want := strings.Fields(valueIDs)
	if want = want[slices.Index(want, "fps"):]; !slices.Equal(slow, want) || len(slow) != 29 {
		t.Errorf("slow values %q, want %q", slow, want)
	}
	if slices.ContainsFunc(ch.Values, func(v protocol.Value) bool { return slices.Contains(slow, v.ID) }) {
		t.Error("a slow value is among the others too")
	}
}

func TestSmallMovesOfTechnicalNumbersAreNotSent(t *testing.T) {
	b := newBoard(t)
	b.settle(frametest.Full())
	f := frametest.Full()
	f.Game.Debug.Fps += 0.3
	f.Game.Debug.FrameTimeMs += 0.02
	f.Game.Debug.Network.PingMs -= 0.3
	f.Game.Debug.Network.BitsPerSecondOut += 300
	f.Game.Debug.Vram.UsedMb += 20
	f.ForceFeedback.Gunfire += 0.02
	f.ForceFeedback.Angular.X.Damping -= 0.02
	if ch := b.frame(f); !ch.Empty() {
		t.Errorf("change = %+v, want nothing", ch)
	}
}
