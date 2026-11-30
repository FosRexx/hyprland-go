//go:generate go run ./internal/gen
package hyprland

import "strings"

type WorkspaceV2 struct {
	Name    string
	Address string
}

type FocusedMonV2 struct {
	Name          string
	WorkspaceAddr string
}

func parseWorkspacev2(data string) (WorkspaceV2, error) {
	parts := strings.SplitN(data, ",", 2)

	if len(parts) != 2 {
		return WorkspaceV2{}, nil
	}

	return WorkspaceV2{Name: parts[0], Address: parts[1]}, nil
}

func (c *Client) OnWorkspacev2(h func(WorkspaceV2) error) func() {
	eventName := "workspacev2"
	return c.addHandler(eventName, func(s string) error {
		e, err := parseWorkspacev2(s)
		if err != nil {
			return err
		}

		return h(e)
	})
}
