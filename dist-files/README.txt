SC Link for Star Citizen (unofficial)

A plugin for Commander. It connects Commander to Star Citizen on the same PC.

This project is unofficial and independent. It is neither endorsed nor
supported by Roberts Space Industries or Cloud Imperium Games.


WHAT THE PLUGIN DOES

- It shows live data from the game on DisplayPad buttons, such as shields,
  fuel and speed.
- It switches status lights that follow the game, such as landing gear down.
- It sends a game action when you press a button that you set up for it.


WHAT THE PLUGIN DOESN'T DO

- It never sends a game action by itself. One button press is one action.
- It can't eject, self-destruct or leave your seat in an emergency.
- It doesn't read the game's memory and doesn't change any game file.
- It doesn't look for data about other players. Texts from the game, such as a
  mission objective, appear as the game writes them.
- It doesn't send data to other computers or over the internet.


SWITCH ON TELEMETRY IN THE GAME

1. Open Options > Comms, FOIP, VR & Head Tracking and scroll to the end of
   the list.
2. Set Game Telemetry to Yes.
3. To send game actions from your buttons, set Game Telemetry Actions to Yes.

The plugin finds the game's passphrase by itself.


INSTALL THE PLUGIN

You need Commander 0.3.0-beta.1 or newer.

1. In Commander, open Settings, go to Logging and files, and click Open next
   to the configuration folder.
2. Open the plugins folder there. Make it if it isn't there.
3. Copy this whole folder into it. The folder's name must be star-citizen.
4. Switch the plugin on in Commander's Settings. Commander asks whether you
   trust the plugin.


UPDATE THE PLUGIN

1. Switch the plugin off in Commander's Settings.
2. In plugins\star-citizen, delete everything except the data folder.
3. Copy the new files into plugins\star-citizen.
4. Switch the plugin on in Commander's Settings. Commander asks for your
   consent again.

Commander 0.3.0-beta.2 and older first say that the plugin's files changed,
and ask for your consent when you switch the plugin on a second time.


SET UP BUTTONS AND LIGHTS

- For a game action, add the step "Plugin action" to a KB7 or DisplayPad
  button.
- For live data, set a DisplayPad button to show a plugin value. The KB7 shows
  no plugin values.
- For lights, pick one of the plugin's signals in Commander's lighting editor.


YOUR DATA

Telemetry
  The game's live data about your ship and your character. The plugin keeps
  it in memory only. It hands the values and signals to Commander on your PC.

Passphrase
  The plugin reads it from your game profile, or from data\passphrase.txt if
  you made that file. The file is plain text. Delete the file to remove it.
  The plugin only reads your game profile and never changes it.

Log lines
  Short lines in Commander's log: the plugin's version, the connection, the
  names of the actions that the game offers, actions that didn't work, and
  faults of the plugin. They hold no passphrase, player name or location.

Recipients
  Only the game and Commander, both on the same PC. This plugin doesn't send
  anything to other computers or over the internet.

On your buttons
  A button can show your player name, in-game location or shard (the group of
  servers you're playing on) if you set it up that way. Before you stream, or
  share a photo or screenshot, check what your buttons show.


YOUR PASSPHRASE

The plugin sends the passphrase to port 2942 on your PC. Whatever program
listens on that port gets the passphrase.

Keep the game's option Local Services Access on Local Only. External opens the
game to your network. The connection isn't encrypted, so others on the network
could read your passphrase and telemetry, and send game actions if you allow
them.

You only need data\passphrase.txt when the plugin can't find the passphrase by
itself, for example because you set it in user.cfg. Then:

1. In the game, click the Game Telemetry Passphrase button to copy it.
2. Paste it into Notepad.
3. Save the file as passphrase.txt in the plugin's data folder.

Never share this file. If someone else may have seen your passphrase, click
Regenerate next to New Game Telemetry Passphrase in the game.

If you made passphrase.txt, it's in the plugin's data folder, which is
inside Commander's configuration folder. To see where that folder is, open
Settings > Logging and files in Commander.

- If the folder is in OneDrive, OneDrive also uploads passphrase.txt.
- If other people use this PC, the location matters too. If the folder is
  inside your own user folder (C:\Users\<username>), other people's accounts
  usually can't open the file, unless they're administrators. If it's anywhere
  else, such as on another drive, they can usually read and change the file.


READY-MADE BUTTONS AND LIGHTS

The templates folder holds a game profile for Star Citizen: DisplayPad buttons
that show shields, hull, fuel, speed and more, six buttons for game actions,
and status lights for the KB7. Read templates\README.md before you copy
anything. It also says how to use your own icons.


CIG'S RULES

One button press is one game action. Don't put the plugin's actions in macros
that repeat.


LIMITS

- Any game patch can change the game's telemetry service. Parts of the plugin,
  or all of it, may then stop working until it's updated.
- An action works only if your game version offers it and Game Telemetry
  Actions is on.
- The plugin runs on Windows only.


HELP, PRIVACY AND SECURITY

For help and privacy questions, open an issue:
https://github.com/Bananenbaas/commander-plugin-star-citizen/issues
Never post a passphrase or personal data there.

Report a security problem privately: open the Security tab of the same page
and choose Report a vulnerability.


LICENSES

The plugin's own code is under the MIT license, see LICENSE.txt. Parts come
from CIG's Star Citizen SDK and stay under CIG's Star Citizen Developer Terms
and Licence, see LICENSE-CIG.txt and NOTICE-CIG.txt. The built program as a
whole is free, non-commercial and only for Star Citizen.
THIRD-PARTY-NOTICES.txt holds the licenses of Go and of the other libraries in
the program.

Star Citizen, Roberts Space Industries, Cloud Imperium and related names and
logos are trademarks of Cloud Imperium Games.
