package hyprland

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"slices"
	"strings"
)

type eventHandler func(string) error

type registeredHandler struct {
	id      uint64
	handler eventHandler
}

type Client struct {
	cmdSocketPath   string
	eventSocketPath string

	handlers map[string][]registeredHandler
	nextID   uint64
}

func (c *Client) addHandler(
	name string,
	handler eventHandler,
) func() {
	if c.handlers == nil {
		c.handlers = make(map[string][]registeredHandler)
	}

	c.nextID++
	id := c.nextID

	c.handlers[name] = append(
		c.handlers[name],
		registeredHandler{
			id:      id,
			handler: handler,
		},
	)

	return func() {
		handlers := c.handlers[name]

		for i, h := range handlers {
			if h.id == id {
				handlers = slices.Delete(handlers, i, i+1)
				break
			}
		}

		if len(handlers) == 0 {
			delete(c.handlers, name)
		} else {
			c.handlers[name] = handlers
		}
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

		for _, handler := range c.handlers[parts[0]] {
			if err := handler.handler(parts[1]); err != nil {
				log.Printf(
					"Event handler %q failed: %v",
					parts[0],
					err,
				)
			}
		}
	}
}
