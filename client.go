package hyprland

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

type eventHandler func(string) error

type Client struct {
	cmdSocketPath   string
	eventSocketPath string

	handlers map[string]eventHandler
}

func (c *Client) addHandler(
	name string,
	handler eventHandler,
) func() {
	if c.handlers == nil {
		c.handlers = make(map[string]eventHandler)
	}

	c.handlers[name] = handler

	return func() {
		delete(c.handlers, name)
	}
}

func NewClient() (*Client, error) {
	instance := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	if instance == "" {
		return nil, fmt.Errorf("HYPRLAND_INSTANCE_SIGNATURE not set! (Is Hyprland running?)")
	}

	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		return nil, fmt.Errorf("XDG_RUNTIME_DIR not set! (Is Linux running?)")
	}

	socketDir := runtimeDir + "/hypr/" + instance

	return &Client{
		cmdSocketPath:   socketDir + "/.socket.sock",
		eventSocketPath: socketDir + "/.socket2.sock",
	}, nil
}

func (c *Client) Query(cmd string) ([]byte, error) {
	conn, err := net.Dial("unix", c.cmdSocketPath)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if _, err := conn.Write([]byte(cmd)); err != nil {
		return nil, err
	}

	return io.ReadAll(conn)
}

func (c *Client) ListenEvents(
	ctx context.Context,
	handler func(Event) error,
) error {
	conn, err := net.Dial("unix", c.eventSocketPath)
	if err != nil {
		return err
	}
	defer conn.Close()

	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	reader := bufio.NewReader(conn)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}

			return err
		}

		event, ok := parseEvent(line)
		if !ok {
			continue
		}

		if err := handler(event); err != nil {
			return err
		}
	}
}

func parseEvent(line string) (Event, bool) {
	parts := strings.SplitN(
		strings.TrimSpace(line),
		">>",
		2,
	)

	if len(parts) != 2 {
		return Event{}, false
	}

	return Event{
		Name: parts[0],
		Data: parts[1],
	}, true
}
