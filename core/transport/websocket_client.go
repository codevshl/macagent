// Package transport: WebSocket client to send events to the iPhone receiver.
// Uses gorilla/websocket for simplicity. Later you can swap to any WS impl.
package transport

import (
	"context"
	"errors"
	"net/http"
	"time"

	"macagent/core/config"
	"macagent/core/control"
	"macagent/core/events"

	"github.com/gorilla/websocket"
)

type WebSocketClient struct {
	cfg    config.Config
	logger *control.Logger

	dialer  *websocket.Dialer
	conn    *websocket.Conn
	cancel  context.CancelFunc
	running bool

	// heartbeat control
	hbStop chan struct{}
	hbDone chan struct{}

	// inbound
	handlers    Handlers
	readStarted bool
}

func NewWebSocketClient(cfg config.Config, logger *control.Logger) *WebSocketClient {
	return &WebSocketClient{
		cfg:      cfg,
		logger:   logger,
		dialer:   &websocket.Dialer{Proxy: http.ProxyFromEnvironment, HandshakeTimeout: cfg.ConnectTimeout},
		handlers: NoopHandlers{},
	}
}

func (c *WebSocketClient) Connect() error {
	if c.running {
		return nil
	}
	url := c.cfg.ServerURL
	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.ConnectTimeout)
	defer func() {
		if !c.running {
			cancel()
		}
	}()

	conn, _, err := c.dialer.DialContext(ctx, url, nil)
	if err != nil {
		return err
	}
	c.conn = conn
	c.cancel = cancel
	c.running = true

	_ = c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	c.logger.Info("WebSocket connected", "url", url)

	// Start inbound reader
	c.startReadLoop()

	return nil
}

// SendKeystroke marshals and writes a KeystrokeEvent.
func (c *WebSocketClient) Send(ev events.KeystrokeEvent) error {
	if !c.running || c.conn == nil {
		return errors.New("websocket not connected")
	}
	payload, err := events.MarshalKeystroke(ev)
	if err != nil {
		return err
	}
	c.conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
	return c.conn.WriteMessage(websocket.TextMessage, payload)
}

// SendContextSync writes a context snapshot.
func (c *WebSocketClient) SendContextSync(cs events.ContextSync) error {
	if !c.running || c.conn == nil {
		return errors.New("websocket not connected")
	}
	bytes, err := events.MarshalContextSync(cs)
	if err != nil {
		return err
	}
	c.conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
	return c.conn.WriteMessage(websocket.TextMessage, bytes)
}

func (c *WebSocketClient) Close() {
	if !c.running {
		return
	}
	c.StopHeartbeat()
	_ = c.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "bye"))
	_ = c.conn.Close()
	if c.cancel != nil {
		c.cancel()
	}
	c.running = false
	c.logger.Info("WebSocket closed")
}

func (c *WebSocketClient) IsConnected() bool {
	return c != nil && c.running && c.conn != nil
}
