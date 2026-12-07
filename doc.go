// Package hyprland provides a Go client for Hyprland's IPC sockets.
//
// The main entry point is [Client]. Create one with [NewClient], then use
// [Client.Query] or typed query helpers (such as [Client.GetActiveWorkspace])
// to request data, and register event handlers before calling
// [Client.ListenEvents].
//
// # Querying Hyprland
//
// Query sends a raw command to Hyprland's command socket (.socket.sock) and
// returns the response bytes. For JSON responses, prefix the command with
// "j/", matching hyprctl's JSON output format:
//
//	data, err := c.Query("j/monitors")
//
// Typed helpers such as [Client.GetActiveWorkspace] wrap Query and unmarshal
// the JSON response into structs defined in this package.
//
// # Events
//
// Hyprland emits events on its event socket (.socket2.sock). Register handlers
// with On<EventName> methods, then start listening:
//
//	ctx, cancel := context.WithCancel(context.Background())
//	defer cancel()
//
//	unsub := c.OnWorkspaceV2(func(e hyprland.EventWorkspaceV2Data) error {
//	  fmt.Println(e.Name)
//	  return nil
//	})
//	defer unsub()
//
//	if err := c.ListenEvents(ctx); err != nil {
//	  log.Fatal(err)
//	}
//
// A handler may be registered more than once. The function returned by an
// On<EventName> method removes that registration. ListenEvents blocks until
// the context is canceled or a handler returns an error.
//
// Event payload types are defined in event_models.go. The corresponding parser
// and On<EventName> methods are generated; run `go generate ./...` after
// changing event model definitions.
package hyprland
