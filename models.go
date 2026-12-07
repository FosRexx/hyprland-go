package hyprland

// Monitor describes a monitor as returned by Hyprland JSON query commands.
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
		ID      *int   `json:"id"`
		Type    string `json:"type"`
		Name    string `json:"name"`
	} `json:"activeWorkspace"`
	SpecialWorkspace struct {
		Address string `json:"address"`
		ID      *int   `json:"id"`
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

// Workspace describes a workspace as returned by Hyprland JSON query commands.
type Workspace struct {
	// Address is the workspace's addressable identity.
	// It is available for both numbered and non-numbered workspaces.
	// Use this when uniquely identifying or referencing a workspace.
	Address string `json:"address"`
	// ID is the numeric identifier of a numbered workspace.
	// It is optional and nil for workspaces without a numeric ID,
	// such as special workspaces.
	ID   *int   `json:"id"`
	Type string `json:"type"`
	// Name is the workspace's name, which may be numeric,
	// custom, or a special workspace name (e.g. "special:magic").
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
