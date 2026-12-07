package hyprland

import "encoding/json"

func (c *Client) GetActiveWorkspace() (ws Workspace, err error) {
	res, err := c.Query("j/activeworkspace")
	if err != nil {
		return
	}

	if err = json.Unmarshal(res, &ws); err != nil {
		return
	}

	return
}
