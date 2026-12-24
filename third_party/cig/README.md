# Files from CIG's Star Citizen SDK

- Source: https://github.com/cig-oss/starcitizen-sdk
- Tag: `sc-5.0.4`
- Commit: `6142464dc436238ea2b69ba714de5605272742ea`

| In this repo | What it is |
|---|---|
| `proto/sc/` | The telemetry schemas from `crates/sc-telemetry-proto/proto/`, unmodified |
| `internal/pb/*.pb.go` | Changed: Go code generated from those schemas by `tools/sdk/genproto` |
| `third_party/cig/LICENSE`, `third_party/cig/NOTICE` | The SDK's license and notice, unmodified |

The schemas and the code generated from them are under CIG's Star Citizen
Developer Terms and Licence, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
They are not under this repo's MIT license.
Other files in `internal/pb/`, such as `pb_test.go`, are this repo's own and
under its MIT license.
