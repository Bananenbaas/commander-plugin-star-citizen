# SC Link for Star Citizen (unofficial)

A plugin for [Commander](https://github.com/Bananenbaas/commander) that
reads the live game state from Star Citizen's local telemetry service and
sends game actions when you press a button. Work in progress: see the
design in [`docs/design/`](docs/design/star-citizen-plugin.md).

This project is unofficial and independent. It is neither endorsed nor
supported by Roberts Space Industries or Cloud Imperium Games. Star Citizen
and related names are trademarks of Cloud Imperium Games.

Support and privacy questions: [Issues](../../issues).

## Licence

The plugin's own code is MIT, see [LICENSE](LICENSE). These files come from
CIG's Star Citizen SDK and stay under CIG's
[Star Citizen Developer Terms and Licence](third_party/cig/LICENSE): the
game's telemetry schemas in `proto/`, the code generated from them in
`internal/pb/*.pb.go`, and the licence and notice in `third_party/cig/`
([source and version](third_party/cig/README.md)). The built program
contains them, so as a whole it is free of charge, non-commercial and only
for Star Citizen.
