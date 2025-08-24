// Package transport: minimal reconnect helper.
// Callers can use this to attempt a blocking reconnect with backoff.
package transport

import (
	"time"

	"macagent/core/config"
)

func (c *WebSocketClient) ReconnectWithBackoff(cfg config.Config, maxTries int) error {
	delay := 300 * time.Millisecond
	for i := 0; i < maxTries; i++ {
		if err := c.Connect(); err == nil {
			return nil
		}
		time.Sleep(delay)
		// simple capped backoff
		delay *= 2
		if delay > 3*time.Second {
			delay = 3 * time.Second
		}
	}
	return ErrReconnectFailed
}
