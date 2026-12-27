# plughost

A test program. It runs Commander's own plugin manager without a window and
without devices, so that a test can see whether Commander and the plugin
understand each other.

**It is no part of the plugin.** The built plugin doesn't contain it, and it is
never shipped.

## License

This folder is under the GNU General Public License, version 2 or later, see
[LICENSE](LICENSE). The program uses the code of
[Commander](https://github.com/Bananenbaas/commander), which is under that
license. The rest of this repo doesn't use Commander's code and has its own
[license](../../README.md#license). The test in `internal/e2e` only starts this
program and talks to it over its input and output.

## Run the test

You need Windows, Go and Git, and a clone of Commander.

```powershell
powershell -ExecutionPolicy Bypass -File .\tools\plughost\run.ps1 -Commander "C:\path\to\commander"
```

Without `-Commander`, the script looks for Commander in the folders beside this
repo. `-Revision` picks a commit of Commander, `HEAD` when you leave it out. It has
to be v0.3.0-beta.3 or newer.
Changes that aren't committed don't count.

The program can only be built inside Commander's source. The script puts a copy
of that commit in a new temporary folder, builds the program there, runs the
test and removes the folder. Commander's own folder is only read.

## What the program does

`plughost -dir <folder>` stops at once unless the folder holds a file named
`plughost-test`. The manager starts every plugin that is on in its folder, so it
must never get a real configuration.

It reads commands, one per line:

| Command | What it does |
|---|---|
| `on <id>` | Switches a plugin on. The first time, it answers yes to Commander's question; after that, a question is an error |
| `off <id>` | Switches a plugin off |
| `action <id> <action>` | Runs an action of the plugin, as after a tap on a button |
| `held <id> <action>` | The same, as after holding the button |
| `state <id> <values…>` | Gives the plugin as Settings shows it, the signals that are on, and the text of a button for each value |
| `loadlayout <folder>` | Loads a configuration. That folder needs the file `plughost-test` too |

It writes one JSON object per line: `log` for a line of Commander's log,
`changed` when Commander would draw its buttons again, `failed` with the action
when its button would show that it didn't work, and `answer` after each command,
with an `error` when the command failed.
