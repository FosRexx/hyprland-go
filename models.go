package hyprland

type Monitor struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Make            string  `json:"make"`
	Model           string  `json:"model"`
	Serial          string  `json:"serial"`
	Width           int     `json:"width"`
	Height          int     `json:"height"`
	PhysicalWidth   int     `json:"physicalWidth"`
	PhysicalHeight  int     `json:"physicalHeight"`
	RefreshRate     float64 `json:"refreshRate"`
	X               int     `json:"x"`
	Y               int     `json:"y"`
	ActiveWorkspace struct {
		Address string `json:"address"`
		ID      int    `json:"id"`
		Type    string `json:"type"`
		Name    string `json:"name"`
	} `json:"activeWorkspace"`
	SpecialWorkspace struct {
		Address string `json:"address"`
		Type    string `json:"type"`
		Name    string `json:"name"`
	} `json:"specialWorkspace"`
	Reserved               []int    `json:"reserved"`
	Scale                  int      `json:"scale"`
	Transform              int      `json:"transform"`
	Focused                bool     `json:"focused"`
	DpmsStatus             bool     `json:"dpmsStatus"`
	Vrr                    bool     `json:"vrr"`
	Solitary               string   `json:"solitary"`
	SolitaryBlockedBy      []string `json:"solitaryBlockedBy"`
	ActivelyTearing        bool     `json:"activelyTearing"`
	TearingBlockedBy       []string `json:"tearingBlockedBy"`
	DirectScanoutTo        string   `json:"directScanoutTo"`
	DirectScanoutBlockedBy []string `json:"directScanoutBlockedBy"`
	Disabled               bool     `json:"disabled"`
	CurrentFormat          string   `json:"currentFormat"`
	MirrorOf               string   `json:"mirrorOf"`
	AvailableModes         []string `json:"availableModes"`
	ColorManagementPreset  string   `json:"colorManagementPreset"`
	SdrBrightness          int      `json:"sdrBrightness"`
	SdrSaturation          int      `json:"sdrSaturation"`
	SdrMinLuminance        float64  `json:"sdrMinLuminance"`
	SdrMaxLuminance        int      `json:"sdrMaxLuminance"`
	HardwareCursorsInUse   bool     `json:"hardwareCursorsInUse"`
	HardwareDetails        struct {
		Backend    string `json:"backend"`
		Hdr        bool   `json:"hdr"`
		Chroma     bool   `json:"chroma"`
		Bt2020     bool   `json:"bt2020"`
		VrrCapable bool   `json:"vrrCapable"`
	} `json:"hardwareDetails"`
}

type Workspace struct {
	Address         string `json:"address"`
	ID              int    `json:"id"`
	Type            string `json:"type"`
	Name            string `json:"name"`
	Monitor         string `json:"monitor"`
	MonitorID       int    `json:"monitorID"`
	Windows         int    `json:"windows"`
	Hasfullscreen   bool   `json:"hasfullscreen"`
	Lastwindow      string `json:"lastwindow"`
	Lastwindowtitle string `json:"lastwindowtitle"`
	Ispersistent    bool   `json:"ispersistent"`
	TiledLayout     string `json:"tiledLayout"`
}

type Event struct {
	Name string
	Data string
}

// type EventName string
//
// const (
// 	EventWorkspaceV2        EventName = "workspacev2"
// 	EventFocusedMonV2       EventName = "focusedmonv2"
// 	EventActiveWindowV2     EventName = "activewindowv2"
// 	EventFullscreen         EventName = "fullscreen"
// 	EventMonitorRemovedV2   EventName = "monitorremovedv2"
// 	EventMonitorAddedV2     EventName = "monitoraddedv2"
// 	EventCreateWorkspaceV2  EventName = "createworkspacev2"
// 	EventDestroyWorkspaceV2 EventName = "destroyworkspacev2"
// 	EventMoveWorkspaceV2    EventName = "moveworkspacev2"
// 	EventRenameWorkspace    EventName = "renameworkspace"
// 	EventActiveSpecialV2    EventName = "activespecialv2"
// 	EventActiveLayout       EventName = "activelayout"
// 	EventOpenWindow         EventName = "openwindow"
// 	EventCloseWindow        EventName = "closewindow"
// 	EventKill               EventName = "kill"
// 	EventMoveWindowV2       EventName = "movewindowv2"
// 	EventOpenLayer          EventName = "openlayer"
// 	EventCloseLayer         EventName = "closelayer"
// 	EventSubmap             EventName = "submap"
// 	EventChangeFloatingMode EventName = "changefloatingmode"
// 	EventUrgent             EventName = "urgent"
// 	EventScreencastV2       EventName = "screencastv2"
// 	EventWindowTitleV2      EventName = "windowtitlev2"
// 	EventToggleGroup        EventName = "togglegroup"
// 	EventMoveIntoGroup      EventName = "moveintogroup"
// 	EventMoveOutOfGroup     EventName = "moveoutofgroup"
// 	EventIgnoreGroupLock    EventName = "ignoregrouplock"
// 	EventLockGroups         EventName = "lockgroups"
// 	EventConfigReloaded     EventName = "configreloaded"
// 	EventPin                EventName = "pin"
// 	EventMinimized          EventName = "minimized"
// 	EventBell               EventName = "bell"
// )
