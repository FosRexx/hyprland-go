//go:generate go run ./internal/gen
package hyprland

type WorkspaceV2 struct {
	Name    string
	Address string
}

type FocusedMonV2 struct {
	Name          string
	WorkspaceAddr string
}
