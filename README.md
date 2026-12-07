# hyprland-go

A Go client library for [Hyprland](https://hypr.land/) IPC.

It connects to Hyprland's Unix sockets and provides:

- a small `Client` API for raw command queries (`Query`)
- typed query helpers (for example `GetActiveWorkspace`)
- typed event subscriptions (`On<EventName>` handlers + `ListenEvents`)

## Requirements

- Go (see `go.mod` for the minimum version)
- A running Hyprland session (`NewClient` reads `HYPRLAND_INSTANCE_SIGNATURE` and `XDG_RUNTIME_DIR`)

## Installation

```bash
go get github.com/FosRexx/hyprland-go
```

## Getting started

### Create a client

```go
package main

import (
	"log"

	hyprland "github.com/FosRexx/hyprland-go"
)

func main() {
	client, err := hyprland.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	_ = client
}
```

### Query Hyprland

`Query` sends a raw command to Hyprland's command socket (`.socket.sock`) and returns the raw response bytes.

For JSON output, prefix the command with `j/` (same as `hyprctl -j ...`):

```go
data, err := client.Query("j/monitors")
if err != nil {
	log.Fatal(err)
}
fmt.Println(string(data))
```

Typed helpers wrap `Query` and decode JSON into Go structs:

```go
ws, err := client.GetActiveWorkspace()
if err != nil {
	log.Fatal(err)
}
fmt.Println(ws.Name, ws.Address)
```

More query helpers can be added over time (see `queries.go` and `models.go`).

### Listen for events

Register handlers, then start the event loop. `ListenEvents` reads from Hyprland's event socket (`.socket2.sock`) and blocks until the context is canceled or a handler returns an error.

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

unsub := client.OnWorkspaceV2(func(e hyprland.EventWorkspaceV2Data) error {
	fmt.Println("workspace:", e.Name)
	return nil
})
defer unsub() // or don't, if you nothing after `ListenEvents` then let the OS cleanup

if err := client.ListenEvents(ctx); err != nil {
	log.Fatal(err)
}
```

The function returned by an `On...` handler unregisters that specific handler.

## Events and code generation

- Event payload structs are defined in `event_models.go` as `Event<Name>Data`.
- `event_parsers.go` and `event_handlers.go` are generated from `event_models.go` by `internal/gen/main.go`.
- After changing `event_models.go`, regenerate:

```bash
go generate ./...
```

Do not edit generated `event_*.go` parser/handler files by hand.

Current generator/parser support is string-field event payloads. Some events are intentionally commented out in `event_models.go` (unsupported v1 formats or non-string payloads).

## Development

```bash
go generate ./...
go vet ./...
go fmt ./...
```

## Documentation

- Go package docs: <https://pkg.go.dev/github.com/FosRexx/hyprland-go>
- Hyprland IPC/hyprctl reference: <https://wiki.hypr.land/Configuring/Using-hyprctl/>

## TODO

- Add more typed query helpers (hyprctl-style commands).
- Support missing event types, including events with non-string field payloads.
