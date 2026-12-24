# Templates for Star Citizen

Ready-made buttons for the DisplayPad and status lights for the KB7. You can
change all of them later in Commander.

Install the plugin and switch it on first. These templates don't work without
it.

You need Commander 0.3.0-beta.1 or newer. An older Commander refuses these
files. They stay where they are and work once you update Commander.

## What you get

On the DisplayPad, top row: shields, hull, fuel, quantum fuel, speed and
altitude. During quantum travel, the speed button shows the time to arrival,
such as `QT 0:48`. In NAV mode, the shields button reads `Shields off`.

Bottom row: buttons for landing gear, ship lights, flight ready, quantum mode,
mining mode and salvage mode.

On the KB7, all keys are white, with these status lights on top:

| Key | Color | On when |
|---|---|---|
| N | green | the landing gear is down |
| O | light blue | the shields are on |
| B | purple | the quantum drive is busy |
| M | red | the ship shows a major warning |

A button with a value that isn't there shows only its name, for example
`Hull` on foot. A button with no name, such as speed, shows only its symbol.

## Which way is yours

- **Commander has no game profile for Star Citizen yet:** follow "Copy the
  ready profile".
- **You have one already:** follow "Add to your own profile".

To find the configuration folder, open Commander's **Settings**, go to
**Logging and files**, and click **Open** next to the configuration folder.

## Copy the ready profile

1. Open the `ready` folder here.
2. Copy everything in it into the configuration folder. If Windows asks,
   merge the folders. If Windows asks to replace a file, stop: you already have
   a profile with that name, so use "Add to your own profile".
3. Right-click Commander's icon in the system tray and choose **Reload
   configuration**.

You now have a game profile named Star Citizen. It's on when the game runs.

To use the status lights, put the game profile on the KB7: open Commander's
window, choose Star Citizen and the KB7, and select **Put on the KB7**.

## Add to your own profile

1. Make a copy of the whole configuration folder first.
2. Copy the `media` folder from `ready` into the configuration folder.
3. Find your profile's file name in the `profiles` folder, such as `sc.toml`.
   The files below have the same name.
4. For the DisplayPad, open `parts\displaypad-buttons.toml` in Notepad. Copy
   the text to the end of `devices\displaypad\profiles\sc.toml`, or make that
   file if it isn't there.
5. For the KB7, open `parts\kb7-status-lights.toml`. Copy the text to the end
   of `devices\kb7\profiles\sc.toml`. Your profile must be on the KB7.
6. Right-click Commander's icon in the system tray and choose **Reload
   configuration**.

Each button position (0 to 11, `position = 0` is the top left) may be in a file
only once. Leave out the buttons for positions that you use already, or give
them a free number.

Each status light name may be in a file only once. If your profile has no
lighting yet, the new lights are the only lit keys. Add a layer for all keys in
the **Lighting** tab.

### Replace a light that guesses

Perhaps your profile has a status light that switches on a key press, such as
one named `quantum` on B. The plugin's light shows the real state, so delete
your old one in the same edit.

A button that names the old light must change in that edit too, or Commander
refuses the whole configuration. In the button, change

```toml
state = "quantum"
```

to

```toml
action = ["plugin star-citizen quantum_drive"]
```

If the button already has an `action`, only delete the `state` line.

## Change things in Commander

Open Commander's window and choose your game profile. Then:

- **A button:** open the **Buttons** tab and choose the button. Under
  **Shows**, pick **Title** or **Plugin value**. Choose the value and the text
  around `{value}`. Under **Look**, choose a color, a symbol or your own
  picture. To run a game action, add the step **Plugin action**.
- **A light:** open the **Lighting** tab. Under **Status lights**, change the
  keys or the color, or add a light and give it a signal of the plugin as its
  name.

Then save.

## Your own icons

A button can use a PNG file in two ways:

- **Picture:** under **Look**, choose **Custom picture**. The PNG fills the
  whole key, and the button shows no title. A square picture of 304 × 304
  pixels works well. Leave a little room at the edges, because the rim of a key
  hides the outer pixels at an angle.
- **Symbol:** under **Commander style**, choose **Choose symbol**. Use white on
  a transparent background. Commander colors it with the button's color and
  adds your title or value below it.

The `symbols` folder of the plugin has white symbols to start with, and
`pictures` has the colored pictures.
