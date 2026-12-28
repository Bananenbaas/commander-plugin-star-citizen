# Files from CIG's Star Citizen SDK

- Source: https://github.com/cig-oss/starcitizen-sdk
- Tag: `sc-5.0.5`
- Commit: `00ce583d9a1788de2fa23da08b6840db21c7c2a0`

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
