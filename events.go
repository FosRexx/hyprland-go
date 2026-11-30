//go:generate go run ./internal/gen
package hyprland

// V2 events

type WorkspaceV2 struct {
	Name    string
	Address string
}

type FocusedMonV2 struct {
	Name          string
	WorkspaceAddr string
}

type ActiveWindowV2 struct {
	Address string
}

// type FullscreenV2 struct {
// 	IsFullscreen bool
// }

type MonitorRemovedV2 struct {
	Id   string
	Name string
	Desc string
}

type MonitorAddedV2 struct {
	Id   string
	Name string
	Desc string
}

type CreateWorkspaceV2 struct {
	Address string
	Name    string
}

type DestroyWorkspaceV2 struct {
	Address string
	Name    string
}

type MoveWorkspaceV2 struct {
	Address       string
	WorkspaceName string
	MonitorName   string
}

type RenameWorkspace struct {
	Address string
	NewName string
}

type ActiveSpecialV2 struct {
	Address     string
	Name        string
	MonitorName string
}

type ActiveLayout struct {
	KeyboardName string
	LayoutName   string
}

type OpenWindow struct {
	Address       string
	WorkspaceAddr string
	WindowClass   string
	WindowTitle   string
}

type CloseWindow struct {
	Address string
}

type Kill struct {
	Address string
}

type MoveWindowV2 struct {
	Address       string
	WorkspaceAddr string
	WorkspaceName string
}

type OpenLayer struct {
	Namespace string
}

type CloseLayer struct {
	Namespace string
}

type Submap struct {
	Name string
}

// type ChangeFloatingMode struct {
// 	Address  string
// 	Floating bool
// }

type Urgent struct {
	Address string
}

// type Screencast struct {
// 	State bool
// 	Owner string
// }

// type ScreencastV2 struct {
// 	State bool
// 	Owner string
// 	Name  string
// }

type WindowTitleV2 struct {
	Address string
	Title   string
}

// type ToggleGroup struct {
// 	State     bool
// 	Addresses []string
// }

type MoveIntoGroup struct {
	Address string
}

type MoveOutOfGroup struct {
	Address string
}

// type IgnoreGroupLock struct {
// 	Enabled bool
// }

// type LockGroups struct {
// 	Enabled bool
// }

type ConfigReloaded struct{}

// type Pin struct {
// 	Address string
// 	Pinned  bool
// }

// type Minimized struct {
// 	Address   string
// 	Minimized bool
// }

type Bell struct {
	Address string
}

// V1 events (not currently supported)

// type Workspace struct {
// 	Address string
// }

// type FocusedMon struct {
// 	Name          string
// 	WorkspaceAddr string
// }

// type ActiveWindow struct {
// 	Class string
// 	Title string
// }

// type MonitorRemoved struct {
// 	Name string
// }

// type MonitorAdded struct {
// 	Name string
// }

// type CreateWorkspace struct {
// 	Address string
// }

// type DestroyWorkspace struct {
// 	Address string
// }

// type MoveWorkspace struct {
// 	Address     string
// 	MonitorName string
// }

// type ActiveSpecial struct {
// 	Address     string
// 	MonitorName string
// }

// type MoveWindow struct {
// 	Address       string
// 	WorkspaceAddr string
// }

// type WindowTitle struct {
// 	Address string
// }

// type ScreencastV1 struct {
// 	State bool
// 	Owner string
// }

// Non-string V1/V2 events are also intentionally left unsupported.
