module github.com/Bananenbaas/commander-plugin-star-citizen

go 1.27

toolchain go1.27.4

require (
	github.com/Bananenbaas/commander-plugins v0.3.0
	github.com/BurntSushi/toml v1.6.0
	golang.org/x/image v0.46.0
	golang.org/x/net v0.60.0
	golang.org/x/sys v0.48.0
	google.golang.org/grpc v1.86.0
	google.golang.org/protobuf v1.36.12
)

require (
	golang.org/x/text v0.42.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260921155816-b14227669459 // indirect
)

replace github.com/Bananenbaas/commander-plugins => ../commander-plugins
