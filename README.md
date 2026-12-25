# SC Link for Star Citizen (unofficial)

A plugin for [Commander](https://github.com/Bananenbaas/commander) that
connects it to Star Citizen on the same PC.

This project is unofficial and independent. It is neither endorsed nor
supported by Roberts Space Industries or Cloud Imperium Games.

**There's no release or download yet. For now, you build the plugin from
source.**

## What it does

- It shows live data from the game on DisplayPad buttons, such as shields,
  fuel and speed.
- It switches status lights that follow the game, such as landing gear down.
- It sends a game action when you press a button that you set up for it.

## What it doesn't do

- It never sends a game action by itself.
- It can't eject, self-destruct or leave your seat in an emergency.
- It doesn't read the game's memory and doesn't change any game file.
- It doesn't look for data about other players. Texts from the game, such as a
  mission objective, appear as the game writes them.
- It doesn't send data to other computers or over the internet.

## Switch on telemetry in the game

1. Open **Options > Comms, FOIP, VR & Head Tracking** and scroll to the end of
   the list.
2. Set **Game Telemetry** to **Yes**.
3. To send game actions from your buttons, set **Game Telemetry Actions** to
   **Yes**.

The plugin finds the game's passphrase by itself.

## Ready-made buttons and lights

The `templates` folder of the built plugin holds a game profile for Star
Citizen: DisplayPad buttons that show shields, hull, fuel, speed and more, six
buttons for game actions, and status lights for the KB7. Its `README.md` says
how to use it and how to use your own icons.

## Build and install

You need Windows, Commander 0.3.0-beta.1 or newer,
[Go](https://go.dev/dl/) 1.27 or newer and [Git](https://git-scm.com/). The
first build downloads the Go
libraries that the plugin uses.

1. In Commander, open **Settings**, go to **Logging and files**, and click
   **Open** next to the configuration folder. Note the folder's path.
2. In PowerShell, run these commands with your configuration folder's path:

   ```powershell
   git clone https://github.com/Bananenbaas/commander-plugin-star-citizen
   cd commander-plugin-star-citizen
   powershell -ExecutionPolicy Bypass -File .\build.ps1 -Install "C:\path\to\configuration folder"
   ```

3. Switch the plugin on in Commander's Settings. Commander asks whether you
   trust the plugin.

Without `-Install`, the script only builds the folder `dist\star-citizen`.

To update, switch the plugin off in Commander's Settings. Then run `git pull`
and the build command again, and switch the plugin on. Commander asks for your
consent again. Commander 0.3.0-beta.2 and older first say that the plugin's
files changed, and ask when you switch the plugin on a second time.

The built folder's `README.txt` says how to set up buttons and lights.

## Your data

| Data | Where it comes from | What happens to it | How to remove it |
|---|---|---|---|
| Telemetry: your ship and your character, live | The game | Kept in memory only; values and signals go to Commander on your PC | Gone when the plugin stops |
| Passphrase | Your game profile (only read), or `data\passphrase.txt` | Sent to port 2942 on your PC | Delete `passphrase.txt`; it's plain text |
| Log lines: the plugin's version, the connection, the names of the actions that the game offers, actions that didn't work, and faults of the plugin | The plugin | Written to Commander's log, without passphrase, player name or location | With Commander's log |

This plugin shares data only with the game and Commander, both on the same PC.
It doesn't send anything to other computers or over the internet.

A button can show your player name, in-game location or shard (the group of
servers you're playing on) if you set it up that way. Before you stream, or
share a photo or screenshot, check what your buttons show.

## Your passphrase

Whatever program listens on port 2942 of your PC gets the passphrase.

Keep the game's option **Local Services Access** on **Local Only**.
**External** opens the game to your network. The connection isn't encrypted,
so others on the network could read your passphrase and telemetry, and send
game actions if you allow them.

You only need `data\passphrase.txt` in the plugin's folder when the plugin
can't find the passphrase by itself. Click the **Game Telemetry Passphrase**
button in the game to copy it, paste it into Notepad, and save the file under
that name. You also need the file if you set the passphrase in `user.cfg`.
Never share the file. If someone else may have seen your passphrase, click
**Regenerate** next to **New Game Telemetry Passphrase**.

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

For maintainers: once a day, the workflow **SDK watch** looks for a new release
of CIG's SDK. It opens a pull request with the new telemetry files, and an
issue when a person is needed. It never merges anything.

GitHub stops the daily run after 60 days without activity in this repo. To
start it again, open **Actions > SDK watch** and click **Enable workflow**, or
run:

```powershell
gh workflow enable sdk-watch.yml
```

As a backup, follow the releases yourself: on
[CIG's repo](https://github.com/cig-oss/starcitizen-sdk), choose
**Watch > Custom > Releases**.

## Help, privacy and security

For help and privacy questions, open an issue under [Issues](../../issues).
Never post a passphrase or personal data there. Report a security problem
privately through the **Security** tab, see [SECURITY.md](SECURITY.md).

## License

The plugin's own code is MIT, see [LICENSE](LICENSE). These files come from
CIG's Star Citizen SDK and stay under CIG's
[Star Citizen Developer Terms and Licence](third_party/cig/LICENSE): the
game's telemetry schemas in `proto/`, the code generated from them in
`internal/pb/*.pb.go`, and the license and notice in `third_party/cig/`
([source and version](third_party/cig/README.md)). The built program
contains them, so as a whole it is free of charge, non-commercial and only
for Star Citizen. The licenses of Go and of the other libraries in the program
are in [THIRD-PARTY-NOTICES.txt](THIRD-PARTY-NOTICES.txt). The test program in
`tools/plughost` uses Commander's code, so that folder is under the
[GPL](tools/plughost/LICENSE); it isn't part of the plugin.

Star Citizen, Roberts Space Industries, Cloud Imperium and related names and
logos are trademarks of Cloud Imperium Games.
