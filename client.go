package hyprland

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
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

func (c *Client) ListenEvents(ctx context.Context) error {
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

		sep := ">>"
		parts := strings.SplitN(line, sep, 2)
		if len(parts) != 2 {
			log.Printf("Failed to split event in 2 by %q, %q", sep, line)
			continue
		}

		handler := c.handlers[parts[0]]
		if handler != nil {
			handler(parts[1])
		}
		// for _, handler := range c.handlers[parts[0]] {
		// 	handler(parts[1])
		// }
	}
}
