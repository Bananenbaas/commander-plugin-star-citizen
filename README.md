# SC Link for Star Citizen (unofficial)

A plugin for [Commander](https://github.com/Bananenbaas/commander) that
connects it to Star Citizen on the same PC.

This project is unofficial and independent. It is neither endorsed nor
supported by Roberts Space Industries or Cloud Imperium Games.

****

## What it does

- It shows live data from the game on DisplayPad buttons, such as shields,
  fuel and speed.
- It controls status lights that follow the game, such as one that shows when
  the landing gear is down.
- It sends a game action when you press a button that you set up for it.
- **Self-destruct**, **Eject** and **Emergency exit** need a version of
  Commander newer than 0.3.0-beta.3. You have to hold the button to run them,
  unless you switch that off for the button.

## What it doesn't do

- It never sends a game action by itself.
- It doesn't read the game's memory and doesn't change any game file.
- It doesn't look for data about other players. Text from the game, such as a
  mission objective, appears as the game sends it.
- It doesn't send data to other computers or over the internet.

## Install

You need Windows and Commander 0.3.0-beta.3 or newer.

1. Download the ZIP file, such as `star-citizen-0.1.0.zip`, from the
   [releases page](https://github.com/Bananenbaas/commander-plugin-star-citizen/releases).
2. In Commander, open **Settings**, go to **Logging and files**, and click
   **Open** next to the configuration folder.
3. Open the `plugins` folder there. If it isn't there, create it.
4. Open the ZIP file and drag the `star-citizen` folder into the `plugins`
   folder.
5. Switch the plugin on in Commander's Settings. Commander asks whether you
   trust the plugin.

The `README.txt` in the `star-citizen` folder says how to set up buttons and
lights.

### Update

1. Switch the plugin off in Commander's Settings.
2. Download the new ZIP file from the
   [releases page](https://github.com/Bananenbaas/commander-plugin-star-citizen/releases).
3. In Commander's Settings, go to **Logging and files** and click **Open** next
   to the configuration folder.
4. In `plugins\star-citizen`, delete everything except the `data` folder. That
   folder holds your own files.
5. Drag the `star-citizen` folder from the new ZIP file into the `plugins`
   folder. If Windows asks to merge the folders, agree. Your `data` folder stays.
6. Switch the plugin on. Commander asks again whether you trust the plugin.

## Switch on telemetry in the game

1. Open **Options > Comms, FOIP, VR & Head Tracking** and scroll to the end of
   the list.
2. Set **Game Telemetry** to **Yes**.
3. To send game actions from your buttons, set **Game Telemetry Actions** to
   **Yes**.

The plugin finds the game's passphrase by itself.

## Ready-made buttons and lights

The `templates` folder of the plugin holds a game profile for Star
Citizen: DisplayPad buttons that show shields, hull, fuel, speed and more, six
buttons for game actions, and status lights for the KB7. Its `README.md` says
how to use it and how to use your own icons.

## Your data

| Data | Where it comes from | What happens to it | How to remove it |
|---|---|---|---|
| Telemetry: your ship and your character, live | The game | Kept in memory only; values and signals go to Commander on your PC | Gone when the plugin stops |
| Passphrase | The game's own settings files (the plugin never changes them), or `data\passphrase.txt` | Sent to port 2942 on your PC | Delete `passphrase.txt`; it's plain text |
| Log lines: the plugin's version, the connection, the names of the actions that the game offers, actions that didn't work, and errors in the plugin | The plugin | Written to Commander's log, without your passphrase, player name or location | Delete Commander's log |

This plugin shares data only with the game and Commander, both on the same PC.
It doesn't send anything to other computers or over the internet.

A button can show your player name, in-game location or shard (the group of
servers you're playing on) if you set it up that way. Before you stream, or
share a photo or screenshot, check what your buttons show.

## Your passphrase

Any program that listens on port 2942 on your PC gets the passphrase.

Keep the game's **Local Services Access** option set to **Local Only**.
**External** opens the game to your network. The connection isn't encrypted,
so others on the network could read your passphrase and telemetry, and send
game actions if you allow them.

You only need `data\passphrase.txt` in the plugin's folder when the plugin
can't find the passphrase by itself. Click the **Game Telemetry Passphrase**
button in the game to copy it, paste it into Notepad, and save the file as
`passphrase.txt` in the plugin's `data` folder. You also need the file if you
set the passphrase in `user.cfg`. Never share the file. If someone else may
have seen your passphrase, click **Regenerate** next to **New Game Telemetry
Passphrase**.

If you made `passphrase.txt`, it's in the plugin's `data` folder, which is
inside Commander's configuration folder. To see where that folder is, open
**Settings > Logging and files** in Commander.

- If the folder is in OneDrive, OneDrive also uploads `passphrase.txt`.
- If other people use this PC, the location matters too. If the folder is
  inside your own user folder (`C:\Users\<username>`), other people's accounts
  usually can't open the file, unless they're administrators. If it's anywhere
  else, such as on another drive, they can usually read and change the file.

## CIG's rules

One button press is one game action. Don't put the plugin's actions in macros
that repeat.

## Limits

Any game patch can change the game's telemetry service. Parts of the plugin,
or all of it, may then stop working until it's updated. An action works only if
your game version offers it and **Game Telemetry Actions** is on.

## New versions of CIG's SDK

For maintainers: once a day, the **SDK watch** workflow looks for a new release
of CIG's SDK. It opens a pull request with the new telemetry files, and an
issue when something needs manual work. It never merges anything.

GitHub stops the daily run after 60 days without activity in this repo. To
start it again, open **Actions > SDK watch** and click **Enable workflow**, or
run:

```powershell
gh workflow enable sdk-watch.yml
```

As a backup, follow the releases yourself: on [CIG's
repo](https://github.com/cig-oss/starcitizen-sdk), choose **Watch > Custom >
Releases**.

## Help, privacy and security

Check this first:

1. In the game, open **Options > Comms, FOIP, VR & Head Tracking** and scroll
   to the end of the list. Set **Game Telemetry** to **Yes**. If you want
   buttons that control the game, such as one for the landing gear, also set
   **Game Telemetry Actions** to **Yes**.
2. In Commander, open **Settings > Plugins** and find this plugin. If there's
   a message below its name and status, read it. It may say what to do.

If that doesn't help, find your problem below.

Most reports go to GitHub, the website that hosts this plugin. On GitHub, a
report or question is called an issue. To open one, follow the link, click
**New issue** and describe the problem. You need a free GitHub account, and
everyone can read what you post.

- **The plugin**: a Star Citizen value on a button is wrong, a Star Citizen
  button or light doesn't work, or the plugin doesn't start. Open an issue on
  [the plugin's
  page](https://github.com/Bananenbaas/commander-plugin-star-citizen/issues).
  Include the game version, your ship and the last lines about the plugin from
  Commander's log. To find them, open **Settings > Logging and files** in
  Commander and click **Open log**. The lines contain `plugin star-citizen`.
  Don't report it to Cloud Imperium Games (CIG). They don't make or support
  this plugin.
- **Commander itself**: a button, light or device doesn't work right in other
  games either, or the problem has nothing to do with this plugin. Open an
  issue on [Commander's page](https://github.com/Bananenbaas/commander/issues).
- **Telemetry in the game**:
  - **Game Telemetry** isn't in the list from step 1: check that the game is
    up to date. If it is, report the missing option to CIG.
  - The game itself shows the same wrong value as your button: report the
    value to CIG. If the game shows the right value, or you're not sure,
    follow **The plugin** above.

  Report to CIG in their [Issue
  Council](https://issue-council.robertsspaceindustries.com/projects/STAR-CITIZEN).
  Describe only the game's problem and leave this plugin out. Don't mention
  StarDeck in your report. That's CIG's own Stream Deck plugin, not this one.
- **A privacy question**: first read [Your data](#your-data) and [Your
  passphrase](#your-passphrase). If they don't answer it, open an issue on [the
  plugin's
  page](https://github.com/Bananenbaas/commander-plugin-star-citizen/issues).
- **A security problem in the plugin**, such as a way to leak the passphrase:
  report it privately, not in an issue. Open the **Security** tab at the top of
  [the plugin's GitHub
  page](https://github.com/Bananenbaas/commander-plugin-star-citizen) and
  choose **Report a vulnerability**. See also [SECURITY.md](SECURITY.md).

Before you post log lines, remove personal data from them, such as your name
in a folder path. Never post your Game Telemetry passphrase or personal data,
even in a private report.

## Build it yourself

For developers. You need Windows, [Go](https://go.dev/dl/) 1.27 or newer and
[Git](https://git-scm.com/). The first build downloads the Go libraries that the
plugin uses.

```powershell
git clone https://github.com/Bananenbaas/commander-plugin-star-citizen
cd commander-plugin-star-citizen
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

This makes the folder `dist\star-citizen`, the same folder as in the ZIP file.
To also copy it into Commander, switch the plugin off in Commander's Settings and
add the path of your configuration folder:

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1 -Install "C:\path\to\configuration folder"
```

## License

The plugin's own code is under the MIT License. See [LICENSE](LICENSE). These
files come from CIG's Star Citizen SDK and stay under CIG's [Star Citizen
Developer Terms and Licence](third_party/cig/LICENSE): the game's telemetry
schemas in `proto/`, the code generated from them in `internal/pb/*.pb.go`, and
the license and notice in `third_party/cig/` ([source and
version](third_party/cig/README.md)). The built program contains them, so it
must stay free of charge and non-commercial, and you may use it only with Star
Citizen. The licenses of Go and of the other libraries in the program are in
[THIRD-PARTY-NOTICES.txt](THIRD-PARTY-NOTICES.txt). The test program in
`tools/plughost` uses Commander's code, so that folder is under the
[GPL](tools/plughost/LICENSE); it isn't part of the plugin.

Star Citizen, Roberts Space Industries, Cloud Imperium and related names and
logos are trademarks of Cloud Imperium Games.
