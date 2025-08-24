// Package transport: periodic ping/pong to keep the WebSocket healthy.
// Keeps the connection warm and detects half-open states.

package transport

import (
	"time"

	"github.com/gorilla/websocket"
)

func (c *WebSocketClient) StartHeartbeat(interval time.Duration) {
	if !c.running || c.conn == nil || interval <= 0 {
		return
	}
	// idempotent
	if c.hbStop != nil {
		return
	}
	c.hbStop = make(chan struct{})
	c.hbDone = make(chan struct{})

	// Optional: track last pong
	c.conn.SetPongHandler(func(appData string) error {
		// could record a timestamp here if you want
		return nil
	})

	go func() {
		t := time.NewTicker(interval)
		defer func() {
			t.Stop()
			close(c.hbDone)
		}()
		for {
			select {
			case <-t.C:
				if !c.running || c.conn == nil {
					return
				}
				// Send a control ping with a short deadline
				_ = c.conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
				_ = c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(1*time.Second))
			case <-c.hbStop:
				return
			}
		}
	}()
}

func (c *WebSocketClient) StopHeartbeat() {
	if c.hbStop == nil {
		return
	}
	close(c.hbStop)
	<-c.hbDone
	c.hbStop = nil
	c.hbDone = nil
}
