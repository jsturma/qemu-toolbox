package qmp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

// Client represents a QMP client connection.
type Client struct {
	conn         net.Conn
	reader       *bufio.Reader
	writer       *bufio.Writer
	mu           sync.Mutex
	eventChan    chan QMPResponse
	closeCh      chan struct{}
	eventHandler func(QMPResponse)
}

// QMPResponse represents a response from the QMP server.
type QMPResponse struct {
	Return interface{}            `json:"return,omitempty"`
	Error  *QMPError              `json:"error,omitempty"`
	Event  string                 `json:"event,omitempty"`
	Data   map[string]interface{} `json:"data,omitempty"`
}

// QMPError represents an error from the QMP server.
type QMPError struct {
	Class string `json:"class"`
	Desc  string `json:"desc"`
}

// QMPGreeting represents the initial greeting from QMP.
type QMPGreeting struct {
	QMP struct {
		Version struct {
			QEMU struct {
				Major int `json:"major"`
				Minor int `json:"minor"`
				Micro int `json:"micro"`
			} `json:"qemu"`
		} `json:"version"`
		Capabilities []string `json:"capabilities"`
	} `json:"QMP"`
}

// Connect establishes a connection to the QMP socket.
func Connect(socketPath, network string) (*Client, error) {
	conn, err := net.Dial(network, socketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	client := &Client{
		conn:      conn,
		reader:    bufio.NewReader(conn),
		writer:    bufio.NewWriter(conn),
		eventChan: make(chan QMPResponse, 10),
		closeCh:   make(chan struct{}),
	}

	// Read the initial greeting
	var greeting QMPGreeting
	if err := client.readJSON(&greeting); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to read greeting: %w", err)
	}

	// Enter command mode
	cmd := map[string]interface{}{
		"execute": "qmp_capabilities",
	}
	if err := client.writeJSON(cmd); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to send qmp_capabilities: %w", err)
	}

	// Read response to qmp_capabilities
	var capResp QMPResponse
	if err := client.readJSON(&capResp); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to read capabilities response: %w", err)
	}

	if capResp.Error != nil {
		conn.Close()
		return nil, fmt.Errorf("qmp_capabilities error: %s", capResp.Error.Desc)
	}

	// Start event listener
	go client.listen()

	return client, nil
}

// Execute sends a QMP command and waits for the response.
func (c *Client) Execute(command string, args map[string]interface{}) (*QMPResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	cmd := map[string]interface{}{
		"execute": command,
	}
	if args != nil {
		cmd["arguments"] = args
	}

	if err := c.writeJSON(cmd); err != nil {
		return nil, fmt.Errorf("failed to write command: %w", err)
	}

	var resp QMPResponse
	if err := c.readJSON(&resp); err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("QMP error: %s", resp.Error.Desc)
	}

	return &resp, nil
}

// Events registers a callback for QMP events.
func (c *Client) Events(handler func(QMPResponse)) {
	c.mu.Lock()
	c.eventHandler = handler
	c.mu.Unlock()
}

// Close closes the QMP connection.
func (c *Client) Close() error {
	close(c.closeCh)
	return c.conn.Close()
}

// listen continuously reads from the connection and dispatches events.
func (c *Client) listen() {
	for {
		select {
		case <-c.closeCh:
			return
		default:
			var msg QMPResponse
			if err := c.readJSON(&msg); err != nil {
				return
			}

			// If it's an event, dispatch it
			if msg.Event != "" {
				c.mu.Lock()
				handler := c.eventHandler
				c.mu.Unlock()

				if handler != nil {
					handler(msg)
				}
			}
		}
	}
}

// readJSON reads and decodes JSON from the connection.
func (c *Client) readJSON(v interface{}) error {
	line, err := c.reader.ReadBytes('\n')
	if err != nil {
		return err
	}
	return json.Unmarshal(line, v)
}

// writeJSON encodes and writes JSON to the connection.
func (c *Client) writeJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := c.writer.Write(data); err != nil {
		return err
	}
	if _, err := c.writer.Write([]byte("\n")); err != nil {
		return err
	}
	return c.writer.Flush()
}
