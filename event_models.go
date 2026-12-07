//go:generate go run ./internal/gen
package hyprland

// Event payload types for Hyprland socket2 events.
//
// These structs are the source of truth for generated event parsers and
// On<EventName> handler registration methods. After changing these types, run:
//
//	go generate ./...
//
// The current generator supports string fields only. Events requiring other
// field types or legacy v1 formats are intentionally left commented out.
//
// V2 events

type EventWorkspaceV2Data struct {
	Name    string
	Address string
}

type EventFocusedMonV2Data struct {
	Name          string
	WorkspaceAddr string
}

type EventActiveWindowV2Data struct {
	Address string
}

// type EventFullscreenV2Data struct {
// 	IsFullscreen bool
// }

type EventMonitorRemovedV2Data struct {
	Id   string
	Name string
	Desc string
}

type EventMonitorAddedV2Data struct {
	Id   string
	Name string
	Desc string
}

type EventCreateWorkspaceV2Data struct {
	Address string
	Name    string
}

type EventDestroyWorkspaceV2Data struct {
	Address string
	Name    string
}

type EventMoveWorkspaceV2Data struct {
	Address       string
	WorkspaceName string
	MonitorName   string
}

type EventRenameWorkspaceData struct {
	Address string
	NewName string
}

type EventActiveSpecialV2Data struct {
	Address     string
	Name        string
	MonitorName string
}

type EventActiveLayoutData struct {
	KeyboardName string
	LayoutName   string
}

type EventOpenWindowData struct {
	Address       string
	WorkspaceAddr string
	WindowClass   string
	WindowTitle   string
}

type EventCloseWindowData struct {
	Address string
}

type EventKillData struct {
	Address string
}

type EventMoveWindowV2Data struct {
	Address       string
	WorkspaceAddr string
	WorkspaceName string
}

type EventOpenLayerData struct {
	Namespace string
}

type EventCloseLayerData struct {
	Namespace string
}

type EventSubmapData struct {
	Name string
}

// type EventChangeFloatingModeData struct {
// 	Address  string
// 	Floating bool
// }

type EventUrgentData struct {
	Address string
}

// type EventScreencastData struct {
// 	State bool
// 	Owner string
// }

// type EventScreencastV2Data struct {
// 	State bool
// 	Owner string
// 	Name  string
// }

type EventWindowTitleV2Data struct {
	Address string
	Title   string
}

// type EventToggleGroupData struct {
// 	State     bool
// 	Addresses []string
// }

type EventMoveIntoGroupData struct {
	Address string
}

type EventMoveOutOfGroupData struct {
	Address string
}

// type EventIgnoreGroupLockData struct {
// 	Enabled bool
// }

// type EventLockGroupsData struct {
// 	Enabled bool
// }

type EventConfigReloadedData struct{}

// type EventPinData struct {
// 	Address string
// 	Pinned  bool
// }

// type EventMinimizedData struct {
// 	Address   string
// 	Minimized bool
// }

type EventBellData struct {
	Address string
}

// V1 events (not currently supported)

// type EventWorkspaceData struct {
// 	Address string
// }

// type EventFocusedMonData struct {
// 	Name          string
// 	WorkspaceAddr string
// }

// type EventActiveWindowData struct {
// 	Class string
// 	Title string
// }

// type EventMonitorRemovedData struct {
// 	Name string
// }

// type EventMonitorAddedData struct {
// 	Name string
// }

// type EventCreateWorkspaceData struct {
// 	Address string
// }

// type EventDestroyWorkspaceData struct {
// 	Address string
// }

// type EventMoveWorkspaceData struct {
// 	Address     string
// 	MonitorName string
// }

// type EventActiveSpecialData struct {
// 	Address     string
// 	MonitorName string
// }

// type EventMoveWindowData struct {
// 	Address       string
// 	WorkspaceAddr string
// }

// type EventWindowTitleData struct {
// 	Address string
// }

// type EventScreencastV1Data struct {
// 	State bool
// 	Owner string
// }

// Non-string V1/V2 events are also intentionally left unsupported.
