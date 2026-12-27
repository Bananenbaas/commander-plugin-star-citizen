# In-game test

What to check in the real game before a release, and after a game patch that
changes the telemetry service. The automatic tests use made-up data, so only
this test shows what the game really sends.

It takes about an hour and a half. Skip what you have no ship for, and write that down.

## Before you start

1. Build and install the plugin, see the [README](../README.md). Set up the
   ready-made game profile and put it on the KB7, see
   [templates/README.md](../templates/README.md).
2. In the game, set **Game Telemetry** to **Yes**. Leave **Game Telemetry
   Actions** on **No** for now.
3. In Commander, for the test only:
   - On the Star Citizen profile, change two DisplayPad buttons, such as quantum
     fuel and mining mode. Let one show the plugin value **Game status and
     plugin connection** and the other **Player activity**. The tables below call
     them Connection and Activity.
   - Let a button on Desktop show the connection too. Commander shows Desktop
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
| 11 | Walk around | Activity: `On foot or EVA`; ship buttons show only their names | |
| 12 | Set a button to **Body temperature**, **Player health** and **Blood oxygen** in turn | Numbers that match the game | |
| 13 | Track a contract, stop tracking it, and track it again, with a button on **Current objective** | The objective, nothing, and the objective again | |
| 14 | Get downed, if you like | The lights **Downed** and later **Dead** go on, and off after you respawn | |

## In a ship

| # | Do this | You see | Result |
|---|---|---|---|
| 15 | Sit in the pilot seat with the power on | Activity: `Pilot seat`; shields, hull, fuel and speed match the game | |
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
| 24 | Switch on mining mode | Activity: `Mining` | |
| 25 | Switch on salvage mode | Activity: `Salvage` | |
| 26 | Switch on scan mode | Activity: `Scanning` | |
| 27 | Sit in a mining or salvage seat of a ship with more seats, such as a MOLE or a Reclaimer | Write down which activity shows | |

## Icons that change

This needs a version of Commander newer than v0.3.0-beta.3. Give each value a
button with the plugin's icon, and switch off **Show the value as text**.

| # | Do this | You see | Result |
|---|---|---|---|
| I1 | Lower and raise the landing gear | Wheels down, an arrow while it moves, and wheels up | |
| I2 | Open and close the doors, then lock and unlock them | The door and the padlock change | |
| I3 | Switch the ship's lights off and on | The icon has a line through it while they're off | |
| I4 | Switch from SCM to NAV | The shield icon has a line through it and is gray | |
| I5 | Leave the ship | Every button shows its own icon again | |

## Actions

There are 193 actions, or 190 in Commander v0.3.0-beta.3 and older, so test the
ones that fit your ship, and first the ones under "Open questions". Press each once with a button that has the step **Plugin
action**, in a place where it does no harm. **Jettison volatile cargo** throws cargo away:
test it with an empty hold or skip it. The log only names actions that the game
refuses, so write down each one that does nothing. **Self-destruct**, **Eject**
and **Emergency exit** can cost you your ship: test them in a ship that you can
lose, or skip them. Hold the button for them; a short press does nothing. They're
missing in Commander v0.3.0-beta.3 and older.

| # | Do this | You see | Result |
|---|---|---|---|
| 28 | Press the action buttons of the ready-made profile | One press is one action in the game | |
| 29 | Press the other actions that fit your ship | The same; write down the ones that do nothing | |
| 30 | Set **Game Telemetry Actions** to **No** and press a button | Nothing happens in the game, and the log says to switch the option on. A DisplayPad button shows a warning sign for 2 seconds (in a version of Commander newer than v0.3.0-beta.3) | |

## Technical information

The values under **Performance and network**, **In-game date and time** and
**Shard** stay empty until you switch them on in the game: set **Game Telemetry
Debug Info** to **Yes**. It is next to the option **Game Telemetry**.

| # | Do this | You see | Result |
|---|---|---|---|
| 31 | Set a button to **FPS** and another to **Shard**, with the option on **No** | Both show only their names | |
| 32 | Set the option to **Yes** | Numbers that match the game's own display. They change at most once a second | |
| 33 | Set a button to **In-game date and time** | The date and time in the game | |

## Open questions

CIG's documents don't answer these. Write down what you see.

| # | Do this | Write down | Result |
|---|---|---|---|
| 34 | Set a button to **Game mode**, in the universe and in Arena Commander | Whether it shows `Persistent Universe` and `Duel`, or another name | |
| 35 | Set a button to **Single pip mode**, and press the actions **Pip mode: one per weapon** and **Pip mode: one per weapon type** | Which one makes it `On`, and how many pips you see then | |
| 36 | Set a button to **Seat name**, and one to **Weapon 1 name** | The names, exactly as they show | |
| 37 | Set buttons to the names of weapons 1 to 4, then leave the ship and come back | Which weapon has which number, and whether the order stays the same | |
| 38 | Switch between weapon presets, with a button on **Weapon preset number** | Whether the number matches the game's own | |
| 39 | Switch a weapon's power off and on, with a button on **Weapon 1 status** | When it shows `No power`, `Not ready` and `Ready` | |
| 40 | Enter and leave a seat, with a button on **Last player event** | Whether each one shows | |
| 41 | Look at the shields per side in ships with one, two and four shield faces | Which sides show a number, and whether they are the right ones | |
| 42 | Use a stick or fly hard, with a button on **Stick shaker (force feedback)** | Whether it ever shows more than `0%` | |
| 43 | Press **Component port locks: toggle all** | What it locks | |
| 44 | Press **Doors: toggle all** and **Door locks: toggle all** | Whether they work, or the log says `FAILED` | |
| 45 | Press the action **Quantum drive** once, with a target set, and press it again during the travel | Whether one short press starts the travel, and whether the second one ends it | |
| 46 | Press **Mining laser beam: switch between high and low** and **Mining laser: switch between fracture and extraction** | What each one changes | |
| 47 | Press **Request docking** twice | Whether the second press cancels the request | |
| 48 | Press **Scanning angle: increase**, **Speed limiter: increase**, **VOIP push to talk** and **FOIP selfie cam** once each | What one short press does | |
| 49 | Fly with a button on **Ambient radiation level** and one on **Altitude above sea level** | Whether the numbers match the game, and where they disappear | |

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
