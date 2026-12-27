SC Link for Star Citizen (unofficial)

A plugin for Commander. It connects Commander to Star Citizen on the same PC.

This project is unofficial and independent. It is neither endorsed nor
supported by Roberts Space Industries or Cloud Imperium Games.


WHAT THE PLUGIN DOES

- It shows live data from the game on DisplayPad buttons, such as shields,
  fuel and speed.
- It controls status lights that follow the game, such as one that shows when
  the landing gear is down.
- It sends a game action when you press a button that you set up for it.
- Self-destruct, Eject and Emergency exit need a version of
  Commander newer than 0.3.0-beta.3. You have to hold the button to run them,
  unless you switch that off for the button.


WHAT THE PLUGIN DOESN'T DO

- It never sends a game action by itself. One button press is one action.
- It doesn't read the game's memory and doesn't change any game file.
- It doesn't look for data about other players. Text from the game, such as a
  mission objective, appears as the game sends it.
- It doesn't send data to other computers or over the internet.


SWITCH ON TELEMETRY IN THE GAME

1. Open Options > Comms, FOIP, VR & Head Tracking and scroll to the end of
   the list.
2. Set Game Telemetry to Yes.
3. To send game actions from your buttons, set Game Telemetry Actions to Yes.

The plugin finds the game's passphrase by itself.


INSTALL THE PLUGIN

You need Windows and Commander 0.3.0-beta.3 or newer.

1. In Commander, open Settings, go to Logging and files, and click Open next
   to the configuration folder.
2. Open the plugins folder there. If it isn't there, create it.
3. Copy the star-citizen folder, the one that this file is in, into it. Keep
   the folder's name.
4. Switch the plugin on in Commander's Settings. Commander asks whether you
   trust the plugin.


UPDATE THE PLUGIN

1. Switch the plugin off in Commander's Settings.
2. Download the new ZIP file from
   https://github.com/Bananenbaas/commander-plugin-star-citizen/releases
3. In Commander's Settings, go to Logging and files and click Open next to the
   configuration folder.
4. In plugins\star-citizen, delete everything except the data folder. That
   folder holds your own files.
5. Drag the star-citizen folder from the new ZIP file into the plugins folder.
   If Windows asks to merge the folders, agree. Your data folder stays.
6. Switch the plugin on in Commander's Settings. Commander asks again
   whether you trust the plugin.


SET UP BUTTONS AND LIGHTS

- For a game action, add the step "Plugin action" to a KB7 or DisplayPad
  button.
- For live data, set a DisplayPad button to show a plugin value. The KB7 can't
  show plugin values.
- For lights, pick one of the plugin's signals in Commander's lighting editor.


YOUR DATA

Telemetry
  The game's live data about your ship and your character. The plugin keeps
  it in memory only. It hands the values and signals to Commander on your PC.

Passphrase
  The plugin reads it from the game's own settings files, or from
  data\passphrase.txt if you made that file. The file is plain text. Delete the
  file to remove it. The plugin only reads the game's settings files and never
  changes them.

Log lines
  Short lines in Commander's log: the plugin's version, the connection, the
  names of the actions that the game offers, actions that didn't work, and
  errors in the plugin. They never include your passphrase, player name or
  location.

Recipients
  Only the game and Commander, both on the same PC. This plugin doesn't send
  anything to other computers or over the internet.

On your buttons
  A button can show your player name, in-game location or shard (the group of
  servers you're playing on) if you set it up that way. Before you stream, or
  share a photo or screenshot, check what your buttons show.


YOUR PASSPHRASE

The plugin sends the passphrase to port 2942 on your PC. Any program that
listens on that port gets it.

Keep the game's Local Services Access option set to Local Only. External opens
the game to your network. The connection isn't encrypted, so others on the
network could read your passphrase and telemetry, and send game actions if you
allow them.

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

Check this first:

1. In the game, open Options > Comms, FOIP, VR & Head Tracking and scroll to
   the end of the list. Set Game Telemetry to Yes. If you want buttons that
   control the game, such as one for the landing gear, also set Game Telemetry
   Actions to Yes.
2. In Commander, open Settings > Plugins and find this plugin. If there's a
   message below its name and status, read it. It may say what to do.

If that doesn't help, find your problem below.

Most reports go to GitHub, the website that hosts this plugin. On GitHub, a
report or question is called an issue. To open one, go to the address, click
New issue and describe the problem. You need a free GitHub account, and
everyone can read what you post.

The plugin
  A Star Citizen value on a button is wrong, a Star Citizen button or light
  doesn't work, or the plugin doesn't start. Open an issue:
  https://github.com/Bananenbaas/commander-plugin-star-citizen/issues
  Include the game version, your ship and the last lines about the plugin
  from Commander's log. To find them, open Settings > Logging and files in
  Commander and click Open log. The lines contain "plugin star-citizen".
  Don't report it to Cloud Imperium Games (CIG). They don't make or support
  this plugin.

Commander itself
  A button, light or device doesn't work right in other games either, or the
  problem has nothing to do with this plugin. Open an issue:
  https://github.com/Bananenbaas/commander/issues

Telemetry in the game
  - Game Telemetry isn't in the list from step 1: check that the game is up to
    date. If it is, report the missing option to CIG.
  - The game itself shows the same wrong value as your button: report the
    value to CIG. If the game shows the right value, or you're not sure,
    follow "The plugin" above.
  Report to CIG in their Issue Council:
  https://issue-council.robertsspaceindustries.com/projects/STAR-CITIZEN
  Describe only the game's problem and leave this plugin out. Don't mention
  StarDeck in your report. That's CIG's own Stream Deck plugin, not this one.

A privacy question
  First read YOUR DATA and YOUR PASSPHRASE in this file. If they don't answer
  it, open an issue:
  https://github.com/Bananenbaas/commander-plugin-star-citizen/issues

A security problem in the plugin
  For example, a way to leak the passphrase. Report it privately, not in an
  issue. On the plugin's GitHub page, open the Security tab and choose Report
  a vulnerability:
  https://github.com/Bananenbaas/commander-plugin-star-citizen

Before you post log lines, remove personal data from them, such as your name
in a folder path. Never post your Game Telemetry passphrase or personal data,
even in a private report.


LICENSES

The plugin's own code is under the MIT License. See LICENSE.txt. Parts come
from CIG's Star Citizen SDK and stay under CIG's Star Citizen Developer Terms
and Licence. See LICENSE-CIG.txt and NOTICE-CIG.txt. Because the built program
contains those parts, it must stay free of charge and non-commercial, and you
may use it only with Star Citizen. THIRD-PARTY-NOTICES.txt holds the licenses
of Go and of the other libraries in the program.

Star Citizen, Roberts Space Industries, Cloud Imperium and related names and
logos are trademarks of Cloud Imperium Games.
