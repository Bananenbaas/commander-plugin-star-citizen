# In-game test

What to check in the real game before a release, and after a game patch that
changes the telemetry service. The automatic tests use made-up data, so only
this test shows what the game really sends.

It takes about an hour. Skip what you have no ship for, and write that down.

## Before you start

1. Build and install the plugin, see the [README](../README.md). Set up the
   ready-made game profile and put it on the KB7, see
   [templates/README.md](../templates/README.md).
2. In the game, set **Game Telemetry** to **Yes**. Leave **Game Telemetry
   Actions** on **No** for now.
3. In Commander, for the test only:
   - On the Star Citizen profile, change two DisplayPad buttons, such as quantum
     fuel and mining mode. Let one show the plugin value **Connection** and the
     other **Situation**.
   - Let a button on Desktop show **Connection** too. Commander shows Desktop
     while the game is off.
   - On the Star Citizen profile, add three status lights on spare KB7 keys, for
     the plugin's signals **Downed**, **Dead** and **Fuel low**.
4. Keep Commander's log at hand. In Commander, open **Settings** and go to
   **Logging and files**.

Fill in **Result** with `ok`, `skipped`, or what you saw instead.

## Connection

| # | Do this | You see | Result |
|---|---|---|---|
| 1 | Start Commander, not the game | Connection: `Offline` | |
| 2 | Start the game and wait for the main menu | `Connected` or `Menu`; write down which, and how long it takes after the start of the game | |
| 3 | Stay in the main menu for 10 minutes | The same as in step 2 | |
| 4 | Enter the universe | `In game`, perhaps `Loading` before it | |
| 5 | Open the pause menu for longer than a minute | `In game`. Write it down if it becomes `No data` after 30 seconds | |
| 6 | From a pilot seat, go back to the main menu | Within a minute all ship values are empty and the plugin's lights are off. Write down what Connection shows | |
| 7 | Go back into the universe, then close the game | Connection on Desktop: `Offline` | |
| 8 | Start the game again without touching Commander | The connection comes back by itself | |
| 9 | Enter the universe and sit in a pilot seat. Set **Game Telemetry Actions** to **Yes**, close the menu, and press the landing gear button | It works, if needed after you press it again 10 seconds later | |
| 10 | At the end: click **Regenerate** next to **New Game Telemetry Passphrase** | The connection works again without help, within a minute | |

## On foot

| # | Do this | You see | Result |
|---|---|---|---|
| 11 | Walk around | Situation: `On foot or EVA`; ship buttons show only their names | |
| 12 | Set a button to **Body temperature**, **Health** and **Oxygen** in turn | Numbers that match the game | |
| 13 | Track a contract, stop tracking it, and track it again, with a button on **Mission objective** | The objective, nothing, and the objective again | |
| 14 | Get downed, if you like | The lights **Downed** and later **Dead** go on, and off after you respawn | |

## In a ship

| # | Do this | You see | Result |
|---|---|---|---|
| 15 | Sit in the pilot seat with the power on | Situation: `Pilot seat`; shields, hull, fuel and speed match the game | |
| 16 | Stay seated for a few minutes | Lights and values are steady and never flicker | |
| 17 | Raise and lower the landing gear | N follows the gear | |
| 18 | Switch between SCM and NAV mode | In NAV mode: `Shields off`, and O is off. In SCM mode: a percentage, and O is on. Write down what Stealth mode shows, if your ship has it | |
| 19 | Travel by quantum drive | B is on while the drive aligns and travels; the speed button counts down, such as `QT 0:48` | |
| 20 | Fly fast and press DisplayPad buttons | They respond as quickly as before | |
| 21 | Fly near the ground and then into space | The altitude matches the game, then disappears | |
| 22 | Repeat step 15 in a Prospector | The fuel is right and the light **Fuel low** isn't on with a full tank | |
| 23 | Leave the seat | The ship's values go away and N, O, B and M go off | |

## Mining, salvage and scanning

| # | Do this | You see | Result |
|---|---|---|---|
| 24 | Switch on mining mode | Situation: `Mining` | |
| 25 | Switch on salvage mode | Situation: `Salvage` | |
| 26 | Switch on scan mode | Situation: `Scanning` | |
| 27 | Sit in a mining or salvage seat of a ship with more seats, such as a MOLE or a Reclaimer | Write down which situation shows | |

## Actions

Press each action once with a button that has the step **Plugin action**, in a
place where it does no harm. **Jettison volatile cargo** throws cargo away:
test it with an empty hold or skip it. The log only names actions that the game
refuses, so write down each one that does nothing.

| # | Do this | You see | Result |
|---|---|---|---|
| 28 | Press the action buttons of the ready-made profile | One press is one action in the game | |
| 29 | Press the other actions that fit your ship | The same; write down the ones that do nothing | |
| 30 | Set **Game Telemetry Actions** to **No** and press a button | Nothing happens in the game, and the log says to switch the option on | |

## Report

Switch the plugin off and on in Commander while you sit in a ship. The log then
holds the list of actions that the game offers there.

Open an issue with the game version, the ships you used, this table, and the
lines about the plugin from Commander's log, among them the ones that start
with `game actions`.

The plugin writes no passphrase, player name or location in the log. Read the
lines before you post them all the same, and never post your passphrase.

## After the test

- Put back the buttons and lights that you changed for the test.
- Correct the list of actions in the [design](design/star-citizen-plugin.md)
  and in `internal/catalog` with the names that the game really offers.
- If a light or value flickers while you stay seated, the game leaves out parts
  of its data. The plugin then needs a short hold.
- Turn every difference into a test before you fix it.
