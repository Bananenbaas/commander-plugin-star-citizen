# SC Link for Star Citizen (unofficial): design

Status: approved on 2026-12-24, being built. Checked against Commander
0.3.0-beta.2 and CIG's SDK `sc-5.0.4`.

## Intent

Commander gets the live state of Star Citizen and can send game actions,
without Star Citizen being built into Commander. The plugin is a separate
program that Commander starts (Commander's `docs/PLUGINS.md`, protocol 1).

The plugin offers a **fixed catalog**, the same for every device: actions,
values, and states (signals). It knows nothing about devices or layouts.
Users place what they want on any device Commander supports. The plugin also
ships **default templates** for known devices, which users start from and
change.

It works with what Commander has today: "Plugin action" steps on KB7 and
DisplayPad buttons, values on DisplayPad buttons, and status lights that
follow a signal (the KB7's N, O and B show the real gear, shields and quantum
state instead of guessing from key presses).

A later step in Commander is a set of buttons per situation (on foot, pilot,
mining, …), switched by plugin signals. It is not part of this design, but
the plugin sends the situation signals it needs from the start.

## Sources

- The game's telemetry service: gRPC on `127.0.0.1:2942`,
  `sc.game.telemetry.v1.GameTelemetryService`, RPCs `TelemetryStream`
  (about 20 frames a second), `ListTriggerableActions`,
  `TriggerGameAction`. Every call sends `authorization: Bearer <passphrase>`.
- CIG's SDK, `github.com/cig-oss/starcitizen-sdk`, tag for game 5.0
  (checked: `sc-5.0.4`, SDK_VERSION says game Alpha 5.0.0): the `.proto`
  files (`crates/sc-telemetry-proto/proto/sc/game/telemetry/v1/api.proto`,
  `types.proto`) and `docs/telemetry-service.md`. CIG's web page "Telemetry
  API" says the same; the API may change in any patch.
- Prior art, read for ideas only:
  - CIG's StarDeck (`github.com/cig-oss/sc-stardeck-plugin`, Stream Deck,
    Rust): reads the passphrase from the game's profile; switches pages by
    situation with a delay; a page the player opened stays until the
    situation changes.
  - Sokren's sc-telemetry-deck (MPL-2.0, TypeScript).

## Goals

1. A Go program, `sc-plugin.exe`, that speaks Commander's plugin protocol 1
   and connects to the game's telemetry service.
2. Finds the passphrase by itself (see Passphrase); keeps working when the
   game starts later, stops, restarts, or the player makes a new passphrase.
3. Offers the catalog below: values, signals and actions, with names
   users see in Commander's editor.
4. Sends a value or signal only when it changes: signals at once, values
   collected and at most every 500 ms (see "Messages to Commander").
5. Ships templates: a DisplayPad layout and KB7 status lights for the
   Star Citizen game profile.
6. A build that produces a ready folder `plugins/star-citizen/` to copy
   into Commander's configuration folder.
7. **SDK watch**: when CIG publishes a new SDK
   release with changed `.proto` files, something starts by itself, so that
   an update is rebuilt, tested and adapted quickly. See "SDK watch".

## Non-goals (for now)

- Situations switching button sets in Commander (a later step in Commander).
- Showing plugin values on the KB7 (Commander refuses them by design).
- Plugin actions from the G703: its buttons live in the mouse's own memory
  and send keys; Commander cannot run a plugin step from them. The G703
  template only suggests key binds.
- Looking up the player's keybinds to press keys for actions that the
  telemetry does not offer. Commander's
  normal key steps cover those.
- Holding an action (`hold_ms`): Commander's `action` message has no press
  and release. Possible later with an id such as `ping_hold`.
- Editing the game's `user.cfg` to switch telemetry on. The README tells
  the player how to switch it on in the game's options.
- Scan results, cargo or anything about other players or ships: the
  telemetry has none, and CIG's license forbids it.
- Remote access, a network port of its own, a window of its own.

## Anti-goals (a failure even if it works)

- **No game action without a deliberate press.** A change in telemetry
  never triggers a game action, directly or indirectly. Actions are sent
  only in answer to Commander's `action` message (a button the player
  pressed). This is CIG's license, section 4.
- No CIG art, icons or logos in the repo or the build. Our own symbols, in
  color where we like.
- No data leaves the PC. No telemetry is written to disk except short log
  lines (no passphrase, no player name, no location in the log). No file path
  of the PC goes into the log, an error or test output either, since it can
  hold the Windows user name.
- Never an action that is not on the plugin's own allowlist. Never
  `v_self_destruct`, `v_eject` or `v_emergency_exit` for a Commander that
  can't ask the player to confirm them (see "Danger zone").
- An action is never repeated by the plugin, never kept for later, and never
  held down for the player.
- No reading of game memory and no writing of game files. The only game
  file read is the player profile for the passphrase.

## Constraints

- **CIG's Star Citizen Developer Terms and Licence** (the SDK's `LICENSE`)
  cover the `.proto` files and what is generated from them: free,
  non-commercial, Star Citizen only, own name and branding, marked as
  unofficial and independent, CIG's license and notices included with every
  copy, no conflicting restrictions on CIG's materials. Before installation,
  explain what the tool does, its limits and how it uses data, with a
  support and privacy contact (the README does this). The plugin's own
  code stays its author's. The program as a whole contains CIG's material, so it
  may only be given away free, for Star Citizen, without ads or donor
  perks. Files that come from CIG's (`proto/`, `internal/pb/`) never go into
  `commander-plugins` or Commander. The CIG web page calls the Viewer "open source"; the SDK's
  LICENSE file says source-available. The LICENSE file is taken as binding.
- **Commander's plugin protocol 1** (`docs/PLUGINS.md`): one JSON object
  per line; ids 1 to 64 of `a-z A-Z 0-9 - _`; names cut at 64; value text
  cut at 64; a line at most 64 KiB; pictures must lie inside the plugin's
  folder; at most 100 `log` messages per 10 s, each cut at 200 characters
  (standard error has the same limits); standard input closed means end
  within 2 s, else Commander kills it; a crash is restarted after 5 s, at most 3 times in 5
  minutes. The plugin's id is its folder name: `star-citizen`, so signals
  are `star-citizen.<signal>` in lighting. Any change to a file outside
  `data\` makes Commander ask for consent again, so also every update.
- **Commander redraws for every change it receives.** Up to 0.3.0-beta.2 its
  DisplayPad loop draws all twelve keys again for each changed value, also
  one that no button shows, before it reads the next key press. Measured:
  with a change every 50 ms, presses are missed for seconds; every 500 ms,
  the delay is a few milliseconds. The plugin therefore paces its values.
- **Toolchain:** Go 1.27.4, the same as Commander. Building needs no Rust,
  Python or `protoc`.
- **Windows** only for now, like Commander's devices.
- The game's actions are rate limited (the same action again within 200 ms
  is refused) and filtered (cutscene, menu). Only actions the running game
  lists in `ListTriggerableActions` work, and only while the player switched
  on **Game Telemetry Actions**.

## Approaches

- **A. Go, own client from CIG's `.proto` files** (chosen):
  the same language and tools as Commander, one language to maintain; the
  client is small (one stream, two calls); tests use a fake gRPC server in
  Go on the same protos; a new game patch means copying the new protos and
  generating again.
- B. Rust with CIG's crates (official client, mock server, field
  catalog): least connection code, but a second language and toolchain.
  Not chosen.
- Rejected: building on Sokren's TypeScript (needs a Node runtime, code we
  do not control); Python (users would need Python installed).

On Commander's side, situations are plugin signals, and Commander, not the
plugin, decides which buttons show. The plugin never names a page or a layout.

## Design

### On disk

```
<Commander configuration folder>/plugins/star-citizen/
  plugin.toml          name = "SC Link (unofficial)",
                       program = "sc-plugin.exe"
  sc-plugin.exe
  data/passphrase.txt  optional, written by the player (see Passphrase)
  pictures/            colored pictures for buttons (assets/pictures/)
  symbols/             white symbols that Commander colors (assets/symbols/)
  templates/           see Templates
  LICENSE.txt  LICENSE-CIG.txt  NOTICE-CIG.txt  THIRD-PARTY-NOTICES.txt
  README.txt           what it does, data use, how to switch telemetry on
```

**Name:** the plugin is **SC Link for Star Citizen (unofficial)** in its texts:
CIG's license asks for an own name with compatibility in plain text. In
Commander it is **SC Link (unofficial)**, because a button of a plugin that is
off reads "<name> is off.", and the long name leaves no room for that. The
plugin's id, the repo and the module path keep their descriptive names.

The templates follow the folder layout that Commander uses when they are
built (`devices/`, `media/`, `profiles/`).

### Passphrase

The plugin makes a list of candidates and tries them in this order:

1. `data\passphrase.txt` in the plugin's folder, if present and not empty
   (trimmed; 1 to 128 printable ASCII characters). It may be UTF-8 or, with a
   byte order mark, UTF-16, which Windows PowerShell's `>` writes. It is only
   needed when the plugin cannot find the passphrase by itself. It lives in
   `data\` because Commander fingerprints every other file of the plugin; the
   plugin itself writes nothing outside `data\` either.
2. While the game runs, its player profiles, as StarDeck does: the attribute
   `GameTelemetryPassphrase` in `USER\Client\*\Profiles\*\attributes.xml`
   (folder names in any letter case, at most 1 MiB read) under the channel
   folder (`LIVE`, `PTU`, `EPTU`). The channel folder is found from the
   running `StarCitizen.exe` (its folder's parent; the most recently started
   one). Only when its path cannot be read, the default install folders
   `C:\Program Files\Roberts Space Industries\StarCitizen\<channel>` are used.
   The most recently changed file comes first, and at most 16 are looked at.
   The game's process is opened with `PROCESS_QUERY_LIMITED_INFORMATION`
   only, never with more: there is an anti-cheat beside it.

The game's files are left alone as much as possible. While the game does not
run, only `passphrase.txt` counts, so the passphrase from a profile is never
offered to another program on the port. The one in `passphrase.txt` still is.

A profile is opened for reading only, for a moment, and in a way that lets the
game write, rename or delete it at the same time. Go's `os.Open` does not
allow the renaming, deleting or replacing (`ReplaceFile`), so the plugin opens
the file itself with all three share modes. Moving another file over an open
one fails in any case, so the file is read into memory at once and closed
before it is parsed.

What a profile held is remembered, and it is opened again only when its time
or size has changed, or when it could not be read or had changed less than 2 s
before. A file that changed less than 500 ms ago stays closed for now, since
the game may still be saving it. What it held before counts until the next
look, also when a changed file cannot be read for a moment. A time in the
future, from a wrong clock, counts as old enough: waiting for it could take
forever. A profile that is not there at a look is forgotten. Everything is
forgotten, so every profile is read again, after the game was off and after
the game refused every candidate. One goroutine owns the finder that remembers
all this.

A candidate that the game refuses is skipped for this round, and the next
one is tried at least 1 s later; so an old `passphrase.txt` never blocks the
right one in the profile. When all are refused: `Wrong passphrase`, wait
10 s, look at everything again. A new round also starts when the game accepted
one or did not answer: the next time it may be another game, or none.

Nothing found while the game does not run is simply `Offline`. Nothing
found at two looks in a row while the game does run is `No passphrase` (at the
first one the game may just be saving its profile), with one log line that
says to switch on Game Telemetry in the game's options, or, when the game's
folder is unknown or it or a profile in it cannot be read, to put the
passphrase in `data\passphrase.txt`. When `passphrase.txt` is there but cannot
be read or holds no usable passphrase, one log line says so; a blank file
counts as none.

The passphrase is never logged, never sent anywhere but `127.0.0.1:2942`.
Errors from the game are logged by their code only, never by their text,
since that text comes from outside.

### Connection

- Connect to `127.0.0.1:2942` only. Each attempt uses a new connection:
  a kept one has a hidden delay of its own of up to two minutes. While the
  game does not answer, try again every 5 s.
- One session: (1) `ListTriggerableActions` with a 5 s limit, which also
  proves the passphrase; (2) when it succeeds, the plugin is **connected**;
  (3) open `TelemetryStream` and read until it ends. Opening the stream
  proves nothing: the game holds back its answer until the first frame, and
  in the main menu there may be no frame. A session never opens a second
  connection: gRPC would do that by itself for an action that is pressed just
  when the connection breaks, and send it late. When an action finds that the
  connection takes no more calls, although the stream may still be open, the
  session ends; the action is not sent again.
- gRPC sends a call again by itself when the game refuses its stream
  (`REFUSED_STREAM`). The plugin stops that for actions, so one press is never
  sent twice.
- The plugin does not check which program owns port 2942 before it sends the
  passphrase: a program that can listen there can usually read the passphrase
  from the game's profile or `passphrase.txt` as well. The check would not tell
  the game from another program named `StarCitizen.exe`, would stop the
  simulator, and would lock every player out on the day the game listens from a
  helper process, to protect a passphrase that only opens the game's own port on
  the same PC.
- Closing a connection can take up to 5 s when the other side reads nothing.
  The end is reported before that, and the program does not wait for it when
  it stops.
- `PERMISSION_DENIED` from the action list counts as connected with an empty
  list: actions may be off in the game's options, and the telemetry must work
  without them. A wrong passphrase gives `UNAUTHENTICATED`.
- The passphrase may stay in the game's profile when Game Telemetry is off, and the
  plugin only looks there while the game runs. When the game does not answer such
  a passphrase for 2 minutes in a row, the log says to switch on Game Telemetry
  if the game has finished loading. The line ends when the game closes. A passphrase from
  `passphrase.txt` says nothing about whether the game runs, so with that file
  there is no such line.
- When a press makes the plugin ask for the action list again and the list is
  another one, the client reports it too. The log gets the first list that is
  not empty, once per run of the plugin.
- `UNAUTHENTICATED`: see Passphrase. `RESOURCE_EXHAUSTED` from the action
  list: wait 2 s, and `status` stays as it was.
  `UNAVAILABLE` from a server that is there (no passphrase in the game yet):
  `No passphrase`, wait 5 s. Every other end, also a clean one: wait 5 s.
  No end of a session is ever followed by an immediate new try.
- Log lines: one when `status` changes between these states, none per try, and
  the same line at most once a minute. A line that was held back is written
  when its minute is over, if it still describes the connection and is not the
  last line already, so the last line does not stay false. When the state stays
  the same but the reason is another one, that line is written once until the
  state changes. That the game is off or does not answer is no new reason, so a
  normal end is one line.
- Frames, link changes, the action list, log lines and the looks for a
  passphrase come from one goroutine at a time, never two at once, and in
  order. The end of a session is reported before anything else happens; when
  the plugin itself stops, nothing more is reported.
- **Stale:** when no frame with a new `header.sequence` comes for too long, the
  signals are switched off and `status` becomes `No data`. How long depends on
  the last frame: 5 s in the game, 30 s with the pause menu open and 5 minutes
  while loading, since a still picture is normal there for a while. The main menu
  has no limit. Without a limit for the pause menu and loading, a player who goes
  back to the main menu could see the last flight until the game closes, if the
  main menu sends no frames. The time starts when the plugin is done with the
  frame, so its own slowness never counts as silence, and a frame without a
  `header` counts as new. The stream stays open;
  the next new frame restores everything. A frame with the same sequence as
  the one before is the same frame sent again and is skipped.
- Messages from the game are limited to 1 MiB, and the headers of an answer to
  16 KiB. A frame that the plugin cannot handle is skipped and logged once; it
  never ends the program.

### The catalog

The catalog offers everything that the telemetry of `sc-5.0.4` has: 180
values, 193 actions and 32 signals. What it leaves out are counters and
internal ids that mean nothing to a player. The ids, their order and where
each comes from are in `internal/catalog`, the texts in
`internal/texts/en.json`.

Ids are the plugin's; names are what users see. "From" is the telemetry
field (`types.proto`). A value's `text` is short (it is cut at 64, and a
key is small); numbers are rounded so that they do not change on every
frame. Entries in the same style may be added later; removing or renaming
an id later breaks users' layouts, so ids are chosen with care.

**Situation signals.** At most one is on, and only while the player is in
the game (`game.state` is in game and there is an `actor`); none while in
the main menu, loading, without a connection, or stale. The pause menu keeps
the situation. Chosen in this order:

| Id | Name | When |
|---|---|---|
| `mining` | Mining | seated, `operator_mode` MINING |
| `salvage` | Salvage | seated, `operator_mode` SALVAGE |
| `scanning` | Scanning | seated, `operator_mode` SCANNING |
| `gunner` | Gunner seat | seated, `crew_role` GUNNER |
| `pilot` | Pilot seat | seated, `crew_role` PILOT |
| `crew` | Crew seat | seated, `crew_role` CREW |
| `on_foot` | On foot or EVA | `locomotion` ON_FOOT or EVA |

A seat without a known role (a passenger seat) has no situation.

A situation must hold for 500 ms before its signal switches, so that quickly
cycling a mode does not flicker (StarDeck has the same idea). The 500 ms
count without a break, and also run out when no new frame comes. When the
clock goes back to before their start, they start again from there. The old
signal goes off in the same moment as the new one goes on. A change to no
situation at all is immediate.

**State signals** (for lighting, and later for buttons):

| Id | Name | On when |
|---|---|---|
| `in_game` | In game | in game with an `actor` |
| `gear` | Landing gear down | `vehicle…flight.state.gear` DEPLOYED or DEPLOYING |
| `shields` | Shields on | `vehicle…power.shield_generators` |
| `quantum` | Quantum drive in use | `quantum_travel.state` ALIGNING or TRAVELING |
| `quantum_ready` | Quantum drive ready | `quantum_travel.state` IDLE |
| `lights` | Ship lights on | `vehicle.state.lights_enabled` |
| `power` | Ship power on | `power.powerplants` |
| `engines` | Thrusters on | `power.engines` |
| `weapons_power` | Weapon power on | `power.weapons` |
| `landed` | Landed | `flight.state.is_landed` |
| `vtol` | VTOL on | `flight.state.vtol` DEPLOYED or DEPLOYING |
| `decoupled` | Decoupled | `settings.ifcs_coupled.active` false while enabled |
| `cruise` | Cruise control | `settings.ifcs_cruise_mode.active` |
| `scm` | SCM mode | `master_mode.mode` SCM |
| `nav` | NAV mode | `master_mode.mode` NAVIGATION |
| `doors_locked` | Doors locked | `doors.lock_state` LOCKED |
| `missile_warning` | Missile warning | annunciator `misl` minor or major |
| `warning` | Major warning | any annunciator major |
| `caution` | Caution | any annunciator minor (normal on a healthy parked ship) |
| `armistice` | Armistice zone | `location.armistice_zone` |
| `crimestat` | CrimeStat | `crime_stat` above 0 |
| `downed` | Downed | event ACTOR_DOWNED or health at 0 while not dead, until dead, spawn, respawn or health rises from 0 |
| `dead` | Dead | event ACTOR_DEAD, until spawn, respawn or health rises from 0 |
| `low_oxygen` | Oxygen low | `vitals.oxygen` below 30 % of max |
| `low_fuel` | Fuel low | `hydrogen_fuel` below 0.2, once this ship has sent any |

The game has a third master mode, Stealth. In it both `scm` and `nav` are off;
the in-game test shows whether it needs a signal of its own.

A state signal whose sub-frame is missing (no vehicle while on foot) is off,
and its values are empty. Ship rows also go off when the actor is not seated
or the game is not in play. `downed` and `dead` are forgotten when the
connection is lost or the player goes back to the main menu; the events are
not always sent, so health counts too. After a spawn or respawn, a health of
0 counts only once health was above 0 or the game sent a downed or dead
event, since a new body may not be filled in yet. After a new connection it
counts at once: the player may really be down. Health above 0 means recovery
only when it was 0 since the player went down, or since the player died when
nothing came before, because the event can come before the health drops. A
downed event while dead says nothing new and is ignored. While the game
loads, events count and health does not, since 0 can then mean that there is
none yet.

`low_oxygen` and `low_fuel` look at the number before rounding, so `20%` can
be shown while the fuel is just below 0.2. A signal is off when the
game sends a state that this version does not know.

Older game versions are reported to send frames with only some sections.
CIG's documentation says a section is present while it applies, and the
plugin follows that. If lights or ship values flicker in the first in-game
test, a short hold is added.

**Texts.** Every text that a user sees in Commander is in
`internal/texts/en.json`: the names, groups and examples of values, the
names, groups, sets, choices and warnings of actions, the names of signals, and
every word and unit that a value can show. How a value is put together is there
too, as patterns such as `{number} {unit}` and `{day} {month} {year}, {time}`,
with the decimal point and the thousands separator. A pattern holds each of its
placeholders once, in any order. The keys are ids. The code knows only those
ids: it never holds such a text and never decides anything on one. "Open" for
doors and "Open" for the pause menu have an id each, since another language may
need two words. There is one language and no system for more, but another file
with the same ids is all that another language needs: it can change every word,
sign, separator and order. The digits, the 24-hour clock and which unit is used
(such as meters and °C) stay as they are. Log lines are not in the file: they are
in English, like Commander's log. A set is a row of actions that belong together,
such as "Landing gear" with the choices "Toggle", "Deploy" and "Retract".

The `hello` holds what Commander's menu needs: for a value its group and
examples, for an action its group, set and choice, `relative` for a choice that
steps (next, previous, increase, decrease), and `confirm` with a warning for the
three dangerous actions. A field with nothing in it is left out. An example is a
list: every state that the value can show, or one text such as `163 m/s`.
A value and the actions that change it are in the same group, and the value has
the name of their set, such as "Landing gear". An action without a set has the
name of the value itself: "Quantum drive" and "Enhanced Stick Precision (ESP)".
Commander then makes one line of them, for a button that shows the value and
runs the action. A test holds the list of pairs. Some that look like a pair have
names of their own:

- "Power plant" and "All power": the actions switch every system, and the value
  is about the power plants only.
- "Advanced HUD (SCM)", "Advanced HUD (NAV)" and "Advanced HUD": one set of
  actions for two values, and the game doesn't say which of the two changes.
- "Single pip mode" and "Pip mode": the actions change this value, but no single
  name fits both. "Pip mode" says nothing with `On` or `Off` below it, and
  the in-game test has to show which choice makes the value `On`.
- "Peak G-force" and "Reset peak G-force": the action only clears the value, and
  the two are in different groups.

Signals have only an id and a name. The name of an action in a set is always
complete ("Landing gear: toggle"), since a Commander that doesn't know sets shows
nothing else. Such a Commander skips the fields. The `hello` takes about 39 KiB. A test
keeps it below 56 KiB, since Commander takes no line above 64 KiB. The numbers
behind values and the list of what is in view aren't used yet.

**Values** (for DisplayPad buttons; `{value}` in the button's text). The example
in the texts file shows the form of each one. The rules:

- A part that the game does not send gives an empty text.
- A setting that this ship does not let you switch is empty, not `Off`.
- `decoupled` is the opposite of the game's "coupled".
- A warning or fault is `None`, `Minor`, `Major` or `No power`. Whether its
  lamp flashes makes no difference.
- `status` is `Offline`, `Connected` (no frame yet), `Menu` (main menu),
  `Loading`, `In game` (also with the pause menu open), `No data` (stale),
  `No passphrase` or `Wrong passphrase`.
- `situation` is the name of the situation signal that is on.
- `shields` is a gray `off` (`#8A93A0`) in NAV mode, where the game always
  switches the shields off, so a red `0%` would look like a fault during every
  trip. The shields per side do the same. A side has a value only when the ship
  has it: four faces are front, back, left and right, two are front and back,
  and with one there is only the total.
- `fuel` is empty until this ship has sent more than 0, since 0 also means "not
  sent".
- `health` is a percentage of 100: an injury lowers the maximum too, which "% of
  max" would hide.
- `speed` is in m/s below 10,000 m/s, and from there on (quantum travel) in km/s.
  `speed_or_eta` is one key that shows what matters at that moment: the quantum
  time left with `QT ` before it while there is one, else the speed.
- `altitude` is empty from 1,000,000 m, the game's "does not apply". The altitude
  above sea level is not sent at all when it does not apply, and can be below 0.
- `light_amplification` is the turret's own night vision in a turret, and the
  ship's elsewhere.
- `player_event` is the latest event of this connection. It is empty before the
  first one and after a lost connection.
- Weapons 1 to 8 follow the order in the frame. Any more only count in
  `weapons_ready`. Without power a weapon is `No power`, whatever else it says.
- Values of the ship, the weapons and the force feedback need a player in a seat.
- Times are in 24 hours. The in-game date and time is the game's own clock; the
  server time says that it is UTC. The time left of a contract is worked out with
  the game's clock, not the PC's.
- `universe_time`, `shard` and the group "Performance and network" are there only
  while the player set **Game Telemetry Debug Info** to **Yes** in the game's
  options. CIG's `docs/telemetry-service.md` describes the option.
- "Performance and network" and "Force feedback" change all the time. Their
  numbers are rounded, the force feedback in steps of 5 %, so that a steady
  situation stays steady.

A value color (`#rrggbb`) is sent only as a warning: shields, hull, fuel,
oxygen and health turn orange below 50 % and red below 25 %, taken from the
rounded number that is shown, and shields that are off turn gray. In every other
case no color is sent, so the button keeps the color that the user chose.
A number that is not finite, or a gauge without a maximum, gives an empty
text: a gauge that the game did not fill in is all zero.

Percentages are kept between 0 and 100. Other numbers that are below 0 or
above these limits after rounding cannot be right or say nothing on a button,
and give an empty text too, such as 99:59 for the quantum ETA (a travel takes
minutes), 100 °C for the body temperature, 999,999,999,999 aUEC, and 9 for the
CrimeStat (the game's scale ends at 5; the signal is on for any number above
0). The limits are together in `internal/catalog/format.go`. Speeds, G-forces, the
outside temperature and the altitude above sea level can be below 0. Altitudes are
in km from 10,000 m on.

Texts of the game lose control characters, characters that turn the direction
of text, line and paragraph separators, invalid bytes and spaces at both ends,
and are cut at 64 characters, before they are compared with what was sent. So a
difference that nobody can see is not sent. A value has changed when its text or its color has.

A ship without a display name is sent with its class name, with or without the
number of that one ship at the end. Only such a name is shortened: the number
and the maker in front go, and the other underscores become spaces. The names of
seats and weapons can be technical too, such as `KLWE_LaserRepeater_S1_877602860581`.
They are shortened in the same way, to `LaserRepeater S1`; when only the maker and a
number are there, nothing is shown.

The game sends the details of a contract once per revision, also in a frame
of a loading screen, so the plugin keeps the details with their revision. The rules below are the same
for the objective, the title, the giver and the other values of the contract.
While a contract is tracked, a new revision without details leaves the text
as it is until they come. While no contract is tracked (none in the frame,
no player state, or revision 0) the value is empty. After that the same
revision brings the text back, and another one starts empty. The main menu
and a lost connection make the plugin forget it. That a ship has sent fuel
is forgotten as soon as the player leaves its seat or the game is not in
play, and when the class name changes: the next ship can be another one of
the same class. When the frames only stand still (`No data`), the same game
goes on: the objective, the fuel, `downed` and `dead` are then kept and come
back with the next new frame; only the situation starts again.

An empty text is sent as `""` and really empties the value: a button with
`Shields {value}` then reads only `Shields`. Commander draws `-` for a value
that was not sent since the plugin started, so the plugin sends every value
once when it starts, empty ones too.

**Actions** (for "Plugin action" steps). A fixed allowlist in the plugin:
id, game action name, group and set. When one runs, the plugin checks that the
game lists it (`ListTriggerableActions`; asked again, at most every 10 s, when it
is missing). If not, it logs once:
`action "<name>" isn't available: this game version doesn't offer it, or Game Telemetry Actions is off`.
When the game did not answer that question, its error counts for those 10 s
instead. Every line about what happened to a press has this form, with the
action's name in quotes.

All 193 actions of CIG's SDK are in it; the running game has the last word. The
first in-game test logs the game's full list (names only, once per program run),
and the allowlist is corrected from it. Sokren's tests report that the game
answers FAILED for doors, door locks and port locks while the normal keys work;
the in-game test shows whether that is still so.

**Danger zone.** The last group holds `self_destruct`, `eject`,
`emergency_exit` and `jettison`. The game's own keys for them are hard to
remember, and what is allowed is the player's choice, not the plugin's. But one
wrong press of the first three can cost the ship. They are offered only to a
Commander whose `hello` names the feature `confirm`, so that it can ask the player
to hold the button; each carries a warning that Commander can show. The plugin
also refuses to send them to any other Commander, with a log line, because a
button can be older than the Commander that runs it. Only the features in
Commander's first `hello` count, never its version number: a `hello` without
features, or with something other than a list, means that it can't confirm.
Commander v0.3.0-beta.3 and older send none. The player can switch off holding
for one button, so the plugin doesn't check how long a button was held.
`jettison` needs no confirmation.

Actions go to the game one at a time, in the order they were pressed, with a
1 s limit each. A press that waited longer than 500 ms, or that comes while
eight others wait, is dropped with a log line: a late toggle is worse than
none. The answer's status (`RATE_LIMITED`, `FILTERED`, …) is logged once per
status and action, not per press. When the game refuses because Game
Telemetry Actions is off, the log says to switch it on. Each of these lines
comes once per connection: a new connection may have another cause, and
`No data` does not count as one. Presses while the game is off count with the
connection before them. "No answer, the game is not connected" does not say
that the action was not sent: it may have gone out just before the connection
ended.

Commander also gets a `failed` message for every press that didn't work, so that
it can show a warning sign on the button:
`{"failed": {"id": "gear", "reason": "The game isn't connected."}}`. It comes once
per press, for each of the causes above, for a dangerous action that this Commander
can't confirm, for an id the plugin doesn't know and for an error in the plugin
itself. It leaves at most about 1.5 s after the press: 0.5 s of waiting and the 1 s
limit. An action that works sends nothing. Commander logs the reason at every
press. The plugin's own log lines stay for the versions of Commander that don't
know the message; those ignore it, with one line in their log.

### Messages to Commander

On start: read Commander's `hello`, answer with the plugin's `hello` (all
values, actions, signals). Then `status` is `Offline` until connected. Each
frame is turned into the catalog's state; only what changed is sent.

- **Signals, `status` and the clearing after a lost connection go at once.**
  They drive the lights and are rare.
- **Values are collected** (the last one wins) and written together, at most
  every 500 ms; the first change after a quiet half second goes at once.
- Every frame is handled; what waits is the outcome, not the frame, so a slow
  Commander never gets a queue of old states and no event is lost. One
  goroutine owns the catalog, which looks at the last frame again when a
  situation's time is up: a frame is never changed after it was handed over.
- **Technical values and force feedback** are written at most once a second, apart
  from the others. A lost connection clears them at once too.
- One goroutine writes; it holds the newest state that was not written yet, so
  when Commander did not read for a while, it gets one message with the state as
  it is now. A change that was undone before it could be written is not written.
- Log lines are written as soon as possible, one after another, and state goes
  first between two of them. At most 98 wait; then the oldest are dropped, not
  the newest, so the last line in Commander's Settings stays true, and a line
  says how many were dropped. With that line and the one being written when
  Commander stopped reading, that makes the 100 that Commander takes in 10 s.
- When the input ends, or writing fails, the program stops within half a
  second, whatever it was doing. It writes what still waits, but waits for that
  and for everything else at most 250 ms together: Commander may not read, the
  game may not read, and a look for the passphrase may hang on a drive.
- A fault (a Go panic) in handling one frame or one action is caught. A frame
  counts only when it was handled whole: after a fault the state stays as the
  frame before left it, and that is what the look every 100 ms for the situation
  works with. That look is guarded in the same way. The log gets the type of the
  fault and the plugin's own function and line where it happened, never its text,
  which can hold something private, nor a file path. Each fault is logged once
  per program run, and at most 20 different ones (10 for frames, 10 for
  actions). A fault anywhere else ends the program, and Commander starts it
  again.

Commander's `pressed`/`released` are ignored (no value has a press action);
`action` runs the game action.

`log` lines (in English, like Commander's log): the plugin's version,
connected, disconnected, where the passphrase came from (never the
passphrase), refused, action not available, and the game's action list once
per program run. At most a few per minute in normal play. The list takes at most
40 lines, since another program on the port could send any number of names; a
last part says how many the game offers and which of the plugin's own it
doesn't offer. An empty list does not count as the one for this run: the player
may still have to switch on Game Telemetry Actions. The line that says
`connected` comes after the list, because Commander's Settings show the last
line. The libraries' own log output is switched off, since standard error ends
up in Commander's log and the game's text could be in it.

Targets: signal line written within 2 ms of the frame's arrival and action
sent within 2 ms of its line (99 of 100); values within 500 ms; a situation
500 to 600 ms after the change.

### Templates

In `templates/`, ready to use without editing. Everything in them can be
changed in Commander's window afterwards. `templates/README.md` says which of
the two ways fits the player: copy a whole game profile, or add the same
tables to a profile that is there already.

- `ready/`: a piece of a configuration folder to copy as it is.
  - `profiles/star-citizen.toml`: the game profile Star Citizen, with the
    program `StarCitizen.exe` and nothing else. It has no KB7 profile: two game
    profiles on one KB7 profile make Commander refuse the whole configuration, so
    a number that is taken already would cost the player everything. A status
    light shows only while the game profile's own KB7 profile is active, so the
    player puts it on the KB7 in Commander.
  - `devices/displaypad/profiles/star-citizen.toml`: all twelve buttons. Top
    row: `shields`, `hull`, `fuel`, `quantum_fuel`, `speed_or_eta` and
    `altitude`, each a white symbol in the button's color with a short text.
    Bottom row: the actions `gear`, `lights`, `flight_ready`,
    `quantum_mode`, `mining_mode` and `salvage_mode`, each a colored
    picture with its word. The plugin sends a color only as a warning.
  - `devices/kb7/profiles/star-citizen.toml`: all keys white, with the status
    lights on top. It has no screen buttons.
  - `media/pictures/star-citizen/` and `media/symbols/star-citizen/` are not in
    the repo: the build copies them from `assets/`. They have a folder of their
    own, because names such as `gear.png` could replace a file of the player.
- `parts/displaypad-buttons.toml` and `parts/kb7-status-lights.toml`: the
  same buttons and status lights, to add to a profile that is there already.
  The lights are N (`star-citizen.gear`), O (`star-citizen.shields`), B
  (`star-citizen.quantum`) and M (`star-citizen.warning`), without a key,
  hold or start value. A button whose `state` names a replaced light must
  change in the same edit, or Commander refuses the whole configuration.
- `g703-star-citizen.md`: keys for the mouse's extra buttons (key steps, not
  plugin actions; see Non-goals).

A button with a symbol gets Commander's frame and keeps its text. A button with
a `picture` fills the whole key and shows no text, so the values use symbols
and only the actions use pictures. A button's file is looked up in Commander's
configuration folder, and one missing file stops the whole DisplayPad
configuration. So the templates use `media/`, and the files are copied there;
removing the plugin then never takes the buttons away.

An icon has the id of a value or an action as its name, since that is how
Commander finds it: `symbols/<id>.png` and, for actions only,
`pictures/<id>.png`. A value and an action with the same id share their icon. A
symbol is a square PNG, white on transparent, without text or a frame: Commander
gives it the color that the user chose for the button and draws the frame. A
picture keeps its own colors, so new icons are symbols. Every value and action has
one, and a test keeps that complete. A symbol has no word in it and has to be clear
on a button without a title. Actions of one set share a drawing, with a small sign
in the corner: an arrow, a check mark, a cross, a plus or a minus.

A value with a state sends `symbol` with its text: `gear-deployed` stands for
`symbols/gear-deployed.png`. Commander then draws that symbol in place of the
button's own one, in the button's color and frame, as long as the button has an
icon of this plugin. The name is the id of the value, a dash and the state. It
comes from the state itself, never from the shown text. The plugin sends it with
every message about such a value, since a message without it brings the button's
own symbol back. Without a state (no ship, or a state that the plugin doesn't
know) it sends none. The symbol of `shields` follows the same limits as its
color: high, half below 50 %, low below 25 %, and off. A warning has
one for none, minor, major and no power. The other levels, and lists such as the
last player event, have only the symbol of the value. A test compares the files with
what is sent, both ways. Commander v0.3.0-beta.3 and older skip the field.

`tools/symbols/` draws the pictures and the symbols into `assets/`, and a
test keeps the committed files the same as what it draws. All of them are our own
drawings. The word on a picture
is set in Barlow Condensed SemiBold; the font and its license, the SIL Open
Font License, are beside the tool. The font is only in the tool, not in the
plugin. Commander tints a button's `symbol`, so a colored drawing can only be
a `picture`.

### License, publishing and contact

- The plugin is **public**. Its own code is under the **MIT
  license** (`LICENSE`), so it puts no restriction on CIG's materials. CIG's
  `.proto` files and the Go generated from them stay under CIG's license
  (`third_party/cig/LICENSE` and `NOTICE`, also copied into the built
  folder); the README says which files are which, and that the built program
  as a whole is free, non-commercial and only for Star Citizen. The built
  folder also holds the licenses of the Go libraries in the program.
- One small test program, `tools/plughost`, uses Commander's code and is
  under Commander's GPL, in its own folder with its own license.
  It is never part of the built plugin.
- The README and `README.txt` in the built folder say, before
  installation: what the plugin does and does not do, its limits (the API
  can change with any patch), what data it reads and that none leaves the
  PC, that it is unofficial and neither endorsed nor supported by CIG, and
  where to go for support and privacy questions.
- **Contact:** GitHub Issues of `commander-plugin-star-citizen` for support
  and privacy questions. Security problems go
  through GitHub's private vulnerability reporting (`SECURITY.md`).
- **Releases:** a tag such as `v0.1.0` or `v0.1.0-beta.1` on `main` makes the
  workflow `release.yml` test and build the plugin and prepare a release with
  three files. It stays a draft until a person publishes it on GitHub.
  - `star-citizen-0.1.0.zip` holds one folder, `star-citizen`, with everything
    from `dist/star-citizen/`. `data` is in it as an empty folder: a file there
    stops the release, since `data` belongs to the user.
  - `plugin-release.json` holds the plugin's id, the version, the oldest version
    of Commander that it works with and the name of the ZIP file. It is not
    in `plugin.toml`, where Commander refuses a key that it doesn't know. Its own
    name never changes, so that a program can find it in any release. The same
    file is in the ZIP file, next to `plugin.toml`, where Commander reads which
    version is installed. `build.ps1` writes it for every build, with the
    version that the program itself says; the release stops if that isn't the tag.
  - `SHA256SUMS.txt` holds the checksums of both, in the form of `sha256sum`.

  `tools/release` makes these files. The workflow sends the ZIP file to
  VirusTotal when the repo has the secret `VIRUSTOTAL`, and links the scan in the
  text of the release. The program logs the tag when it starts:
  `SC Link v0.1.0`. A build from another commit logs that commit.

### Repos

- **`Bananenbaas/commander-plugins`**, MIT: the overview of plugins
  (`README.md`, and `plugins.json` for programs) and the shared code. Its Go
  package `protocol` speaks Commander's plugin protocol 1 and is used by
  every plugin written in Go. It is written from `docs/PLUGINS.md`, not
  copied from Commander, because Commander is GPL and a plugin importing
  Commander's code would become GPL.
- **`Bananenbaas/commander-plugin-star-citizen`**: this plugin, with its own
  license, releases and issues.

No git submodules: the overview links to the plugin repos. Installing means
copying the folder `star-citizen` from the ZIP file of a release into the
`plugins/` folder of Commander's configuration folder.

Layout of `commander-plugin-star-citizen`:

```
go.mod                       module github.com/Bananenbaas/commander-plugin-star-citizen
cmd/sc-plugin/               main: wires the parts together
internal/passphrase/         data\passphrase.txt and the game profile
internal/telemetry/          gRPC client: sessions, retries, stale, actions
internal/telemetry/telemetrytest/  a fake game, for tests and tools/scsim
internal/catalog/            frame → values and signals; action allowlist
internal/texts/              every text that a user sees in Commander, in en.json
internal/outbox/             what waits to be written to Commander
internal/notices/            tests that THIRD-PARTY-NOTICES.txt is complete
internal/templatecheck/      tests of templates/ and the pictures it uses
internal/frametest/          made-up frames for tests, a new one per call
internal/pb/                 Go generated from CIG's .proto files
proto/                       CIG's .proto files, unchanged, and SDK_TAG
third_party/cig/             CIG's LICENSE and NOTICE
LICENSE  SECURITY.md         MIT, the plugin's own code
templates/  assets/pictures/  assets/symbols/
internal/e2e/                the plugin against the real Commander
tools/                       symbols, scsim (a fake game), release
tools/plughost/              a module of its own, GPL: Commander's plugin
                             manager for internal/e2e, never shipped
tools/sdk/                   a module of its own: genproto, sdkwatch
build.ps1                    builds dist/star-citizen/
.github/workflows/           ci.yml (vet, test, race, build), sdk-watch.yml,
                             release.yml
.github/scripts/             the two halves of the SDK watch, virustotal.sh
```

### SDK watch

To generate the Go code, run `go -C tools/sdk run ./genproto -root ../..` in
the root of the repo. After an error the old files are back, unless the error
says that undoing failed. A killed run can leave a mix and a folder
`internal/pb/.genproto-*`: delete that folder and restore the files with git.

The watch is a GitHub Actions workflow in this repo, rather than a local
scheduled task: it needs no PC to be on, and its results land where the code
is.

- Runs once a day (cron) and by hand (`workflow_dispatch`), one run at a
  time.
- Reads the newest tag of `cig-oss/starcitizen-sdk` that looks like
  `sc-5.0.4`, and compares the whole proto folder, `LICENSE` and `NOTICE`
  with the copies here. A new file counts: CIG announces a breaking change
  as a new package version beside the old one. The tag the repo is on is kept
  in `proto/SDK_TAG`.
- Nothing changed: a small pull request that only updates `proto/SDK_TAG`.
- Changed: on a branch `sdk/<tag>` it copies the new files, generates the Go
  code again, runs vet, the tests and the build, and opens a **pull request**
  with the tag, the game version, a summary of what changed (messages,
  fields, enum values) and the results. When a step fails, a field that the
  catalog uses is gone, a file was added or removed, or the license
  changed, it also opens an **issue**. When the pull request cannot be made,
  the issue says so, so a change is never missed.
- Never merges by itself, never publishes a build. Adapting the code to a
  change is done by hand on that pull request.
- When the branch for a tag exists in this repo, or a pull request from it,
  open or closed, the daily run leaves it alone, so work on it is never
  overwritten. A pull request from a fork does not count. To start again:
  delete the branch and run the watch by hand.
- `tools/sdk/sdkwatch` compares the compiled schemas, not their text. It ends
  with 0 when no person is needed, 3 when one is, and 1 when it could not
  compare. A field that is gone calls a person only if it is in `used.txt`,
  the list of fields the plugin uses. A test keeps that list equal to what the
  program's code reads and sends. Everything else that is gone is in the
  summary, and a step fails if the code needed it.
- A `sc-*` tag that is newer but has another form, such as a preview, gives one
  issue. The issue names the commit, never the tag, since a tag's name can
  hold any text. Closing the issue is enough: it is not opened again.
- An issue is not opened while the watch has an open one with the same title.
  Issues and pull requests by others don't count, or anyone could silence the
  watch.
- Run by hand with `simulate`, the watch takes the present release, replaces a
  used field with a made-up one, and does the rest for real on the branch
  `sdk/simulated`, with "[Test]" in the titles. To repeat the test, delete that
  branch.
- Two jobs: one with read rights only downloads, generates and tests; one
  with the workflow's `GITHUB_TOKEN` (contents, pull requests and issues
  write) runs none of that code. Text from outside never reaches a shell
  line. The second job takes only the files it knows by name, and refuses a
  summary with characters that could be a link, a mention or the end of a code
  block.
- `ci.yml` makes the generated code again and compares it before it runs any
  code of the branch. The other way round, bad code in `internal/pb` could
  hide itself from that check. No workflow uses a cache for Go, so what runs
  in one cannot reach another through it.
- GitHub stops scheduled workflows in a public repo after 60 days without
  activity. The README says how to switch it on again, and
  following CIG's releases on GitHub is a backup. The checks on a pull request
  made by the watch start after a click on "Approve workflows to run".

### Testing

Passphrases in tests are made up. The test that reads the real process list
does not report what it found. The race detector needs cgo, which the released
program does not use, so only that step in CI switches it on.

- Unit tests for `catalog`: frames in, values and signals out, including
  the situation order and the 500 ms hold, missing sub-frames, and the
  stale rule.
- `passphrase`: profile XML samples (found, missing, blank, invalid), file
  first, several profiles.
- A fake telemetry server in Go (same protos) for `telemetry`: wrong
  passphrase, new passphrase, server gone, silent menu, frozen sequence,
  every way a session can end, action answers. With virtual time, so hours
  of retries are tested in a second.
- The texts: the file and the code have the same ids, and a replay with every text
  replaced by another one sends the same signals, actions, colors and changes at
  the same moments.
- Odd frames: every part missing in turn, numbers that are not finite, huge
  texts, unknown enum values, and random bytes (fuzzing).
- The scripts of the SDK watch, with made-up repos. They run on Linux only, as
  the watch does; `SC_SCRIPTS=1` tests them on Windows too, in about a minute.
- A protocol test that runs the program with a scripted Commander side, a
  long run in virtual time (a soak test; `SC_SOAK=8` makes it eight hours), and
  replays of made-up sessions in `cmd/sc-plugin/testdata/sessions/`: one frame
  per line with its time in ms (a line without a frame stops the game), and the
  output that must follow. The times end in 7 ms, so that no frame falls together
  with a timer. After a wanted change, `go test ./cmd/sc-plugin -run TestReplay
  -update` writes the output files again; read what changed.
- A run against Commander's real plugin manager and layout loader, built from
  a temporary copy of a commit of Commander's source:
  `tools/plughost/run.ps1`. Commander itself is not touched. Without the script
  the test in `internal/e2e` is skipped, also in CI. The plugin in it is the test
  build of `cmd/sc-plugin`, which differs from the shipped program in two things:
  the game's address comes from outside, and it never looks for the real game or
  its passphrase. The test host stops unless its folder holds the file
  `plughost-test`: the manager starts every plugin that is on, so it must never
  get a real configuration.
- `tools/scsim`, a fake game on the real port, so that buttons and lights can
  be seen working without the game: `go run ./tools/scsim`, with the word
  `simulator` in `data\passphrase.txt`, to be deleted afterwards. It plays a
  made-up minute again and again, or with `-session` a file as the replays use,
  and sends 20 frames a second. Gear, shields and lights follow the plugin's
  actions until the session itself changes them. It listens on this PC only, does
  not start while the game runs or the port is in use, and stops when the game
  starts: from then on the plugin offers the passphrase of the real game. It never
  prints a passphrase that it received, nor an action name that it does not know.
- In the game, by hand: the situations (including a multi-crew mining
  or salvage ship such as the MOLE or Reclaimer, to see whether a crew or
  turret seat reports MINING or SALVAGE), N/O/B lighting, the action list,
  and whether `shield_generators` is false in NAV mode, so that the KB7's
  light for the shields goes off too.
