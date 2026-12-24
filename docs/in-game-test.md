# In-game test

What to check in the real game before a release, and after a game patch that
changes the telemetry service. The automatic tests use made-up data, so only
this test shows what the game really sends.

It takes about an hour. Skip what you have no ship for, and write that down.

## Before you start

1. Build and install the plugin, see the [README](../README.md). Use the
   ready-made game profile in `templates`.
2. In the game, set **Game Telemetry** and **Game Telemetry Actions** to
   **Yes** before you start. Without the second one, the game may offer no
   actions.
3. Set two free DisplayPad buttons to a plugin value: one to **Connection**,
   one to **Situation**.
4. Keep Commander's log at hand. In Commander, open **Settings** and go to
   **Logging and files**.

Fill in **Result** with `ok`, `skipped`, or what you saw instead.

## Connection

| # | Do this | You see | Result |
|---|---|---|---|
| 1 | Start Commander, not the game | Connection: `Offline` | |
| 2 | Start the game and wait for the main menu | Connection: `Menu` | |
| 3 | Stay in the main menu for 10 minutes | Still `Menu` | |
| 4 | Enter the universe | `Loading`, then `In game` | |
| 5 | Open the pause menu for longer than 10 seconds | Still `In game` | |
| 6 | At the end: click **Regenerate** next to **New Game Telemetry Passphrase** | The connection works again without help, within a minute | |
| 7 | Close the game | `Offline`; all values empty, all lights of the plugin off | |

## On foot

| # | Do this | You see | Result |
|---|---|---|---|
| 8 | Walk around | Situation: `On foot or EVA`; ship buttons show only their names | |
| 9 | Set a button to **Body temperature**, **Health** and **Oxygen** in turn | Numbers that match the game | |
| 10 | Track a contract, stop tracking it, and track it again, with a button on **Mission objective** | The objective, nothing, and the objective again | |
| 11 | Get downed, if you like | Signals **Downed** and later **Dead** go on, and off after you respawn | |

## In a ship

| # | Do this | You see | Result |
|---|---|---|---|
| 12 | Sit in the pilot seat with the power on | Situation: `Pilot seat`; shields, hull, fuel and speed match the game | |
| 13 | Stay seated for a few minutes | Lights and values are steady and never flicker | |
| 14 | Raise and lower the landing gear | N follows the gear | |
| 15 | Switch between SCM and NAV mode | In NAV mode: `Shields off`, and O is off. In SCM mode: a percentage, and O is on | |
| 16 | Travel by quantum drive | B is on while the drive aligns and travels; the speed button counts down, such as `QT 0:48` | |
| 17 | Fly fast and press DisplayPad buttons | They respond as quickly as before | |
| 18 | Fly near the ground and then into space | The altitude matches the game, then disappears | |
| 19 | Repeat step 12 in a Prospector | The fuel is right and **Fuel low** isn't on with a full tank | |
| 20 | Leave the seat | The ship's values go away and N, O, B and M go off | |

## Mining, salvage and scanning

| # | Do this | You see | Result |
|---|---|---|---|
| 21 | Switch on mining mode | Situation: `Mining` | |
| 22 | Switch on salvage mode | Situation: `Salvage` | |
| 23 | Switch on scan mode | Situation: `Scanning` | |
| 24 | Sit in a mining or salvage seat of a ship with more seats, such as a MOLE or a Reclaimer | Write down which situation shows | |

## Actions

Press each action once with a button that has the step **Plugin action**, in a
place where it does no harm. **Jettison volatile cargo** throws cargo away:
test it with an empty hold or skip it.

| # | Do this | You see | Result |
|---|---|---|---|
| 25 | Press the six action buttons of the ready-made profile | One press is one action in the game | |
| 26 | Press the other actions that fit your ship | The same; write down the ones that do nothing | |
| 27 | Set **Game Telemetry Actions** to **No** and press a button | Nothing happens in the game, and the log says to switch the option on | |

## Report

Open an issue with the game version, the ships you used, this table, and the
lines about the plugin from Commander's log, among them the ones that start
with `game actions`.

The plugin writes no passphrase, player name or location in the log. Read the
lines before you post them all the same, and never post your passphrase.

## After the test

- Correct the list of actions in the [design](design/star-citizen-plugin.md)
  and in `internal/catalog` with the names that the game really offers.
- If a light or value flickers in step 13, the game leaves out parts of its
  data. The plugin then needs a short hold.
- Turn every difference into a test before you fix it.
