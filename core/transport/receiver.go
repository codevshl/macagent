// Package transport: WebSocket read loop for inbound control messages.
package transport

import (
	"encoding/json"

	"macagent/core/control"
	"macagent/core/events"

	"github.com/gorilla/websocket"
)

func (c *WebSocketClient) SetHandlers(h Handlers) {
	if h == nil {
		c.handlers = NoopHandlers{}
	} else {
		c.handlers = h
	}
}

// startReadLoop begins a goroutine to consume inbound frames.
func (c *WebSocketClient) startReadLoop() {
	if !c.running || c.conn == nil {
		return
	}
	if c.readStarted {
		return
	}
	c.readStarted = true

	go func(conn *websocket.Conn, logger *control.Logger) {
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				logger.Warn("WebSocket read loop ended", "err", err)
				return
			}
			var env events.Envelope
			if err := json.Unmarshal(data, &env); err != nil {
				logger.Warn("Failed to parse inbound envelope", "err", err)
				continue
			}
			switch env.Type {
			case "context_sync_request":
				c.handlers.OnContextSyncRequest()
			default:
				// Unknown message types are ignored in Phase 1
				logger.Info("Inbound message ignored", "type", env.Type)
			}
		}
	}(c.conn, c.logger)
}
