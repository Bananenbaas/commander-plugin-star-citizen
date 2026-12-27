# Templates for Star Citizen

Ready-made buttons for the DisplayPad and status lights for the KB7. You can
change all of them later in Commander.

Install the plugin and switch it on first. These templates don't work without
it.

You need Commander 0.3.0-beta.3 or newer. Older versions of Commander can't load
these files. The files stay where they are and work once you update Commander.

## What you get

On the DisplayPad, top row: shields, hull, fuel, quantum fuel, speed and
altitude. During quantum travel, the speed button shows the time to arrival,
such as `QT 0:48`. In NAV mode, the shields button reads `Shields off`.

Bottom row: buttons for landing gear, ship lights, flight ready, quantum mode,
mining mode and salvage mode.

On the KB7, all keys are white. These keys change color when their status light
is on:

| Key | Color | On when |
|---|---|---|
| N | green | the landing gear is down |
| O | light blue | the shields are on |
| B | purple | the quantum drive is in use |
| M | red | the ship shows a major warning |

When a value isn't available, the button shows only its symbol and any other
text, such as `Hull` when you're on foot. A button with no other text, such as
speed, then shows only its symbol.

## Choose how to install the templates

- **Commander has no game profile for Star Citizen yet:** follow "Copy the
  ready-made profile".
- **You have one already:** follow "Add to your own profile".

To find the configuration folder, open Commander's **Settings**, go to
**Logging and files**, and click **Open** next to the configuration folder.

## Copy the ready-made profile

1. Open the `ready` folder, which is next to this file.
2. Copy everything in it into the configuration folder. If Windows asks,
   merge the folders. If Windows asks to replace a file, stop: you already have
   a profile with that name, so use "Add to your own profile".
3. Right-click Commander's icon in the system tray and choose **Reload
   configuration**.

You now have a game profile named Star Citizen. Commander uses it while
the game is running.

To use the status lights, put the game profile on the KB7: open Commander's
window, choose Star Citizen and the KB7, and select **Put on the KB7**.

## Add to your own profile

1. Make a copy of the whole configuration folder first.
2. Copy the `media` folder from `ready` into the configuration folder.
3. Find your profile's file name in the `profiles` folder, such as `sc.toml`.
   The files below have the same name.
4. For the DisplayPad, open `parts\displaypad-buttons.toml` in Notepad. Copy
   the text to the end of `devices\displaypad\profiles\sc.toml`, or create that
   file if it isn't there.
5. For the KB7, open `parts\kb7-status-lights.toml`. Copy the text to the end
   of `devices\kb7\profiles\sc.toml`. Your profile must be on the KB7.
6. Right-click Commander's icon in the system tray and choose **Reload
   configuration**.

Each button position (0 to 11, `position = 0` is the top left) can appear
only once in a file. Leave out the buttons for positions you already use, or
give them unused numbers.

Each status light name can appear only once in a file. If your profile has no
lighting yet, the new lights are the only lit keys. Add a layer for all keys in
the **Lighting** tab.

### Replace a light that doesn't follow the game

Your profile may have a status light that switches on or off when you press a
key, such as one named `quantum` on B. The plugin's light shows the real state,
so delete your old one in the same edit.

If a button uses the old light, change that button in the same edit. Otherwise,
Commander can't load any of your configuration. In the button, change

```toml
state = "quantum"
```

to

```toml
action = ["plugin star-citizen quantum_drive"]
```

If the button already has an `action`, only delete the `state` line.

## Change things in Commander

These steps use the names in versions of Commander newer than 0.3.0-beta.3. In
older versions, some names are different.

Open Commander's window and choose your game profile.

To change a button, open the **Buttons** tab and choose the button. Then:

- **To show live data:** under **What this button shows**, choose **Plugin** and
  pick a value. To add your own text, use **Text before the value** and **Text
  after the value** under **How this button looks**.
- **To change its icon or colors:** use **How this button looks**. Under
  **Icon**, choose an icon. To see all of them, select **More icons...**. To
  hide the text or the frame, switch off **Show text** or **Show frame**.
- **To run a game action:** under **What this button does**, select **Add
  step**, then **Plugin action**, and choose the action.

To change a light, open the **Lighting** tab. Under **Status lights**, change the
keys or the color. To add a light, select **Add status light** and choose one of
the plugin's signals in the list next to its name.

Then select **Save**.

## Your own icons

You can use your own PNG file in two ways:

- **As a picture that fills the button:** under **What this button shows**,
  choose **Picture**, then **Choose picture**. A square picture of 304 × 304
  pixels works well. Leave a little room at the edges, because the key's rim
  hides the outer pixels when you look at it from an angle.
- **As an icon:** under **How this button looks**, select **More icons...**, then
  **From a file**. Use white on a transparent background. Commander gives it the
  button's icon color.

The plugin comes with its own icons. Its `symbols` folder has a white symbol for
every value and action, and its `pictures` folder has a few colored pictures. Each file has the id of its value or
action as its name, such as `shields.png` or `gear.png`.

When a button shows a value and has the plugin's icon for it, many icons change
with the value. For example, the landing gear icon shows whether the gear is up or
down. This needs a version of Commander newer than 0.3.0-beta.3.
