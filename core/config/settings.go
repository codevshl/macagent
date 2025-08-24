// Package config: centralized runtime configuration (load/save/defaults).
package config

import "time"

type Config struct {
	// Transport
	ServerURL         string        // ws(s)://host:port/path for iPhone app
	ConnectTimeout    time.Duration // dial timeout
	HeartbeatInterval time.Duration // ping interval

	// Events
	EventBuffer int // channel buffer size for keystrokes

	// Context
	RollingBufferRunes int // runes to retain for resync snapshots
}

func Default() Config {
	return Config{
		ServerURL:          "ws://127.0.0.1:8080/stream",
		ConnectTimeout:     3 * time.Second,
		HeartbeatInterval:  2 * time.Second,
		EventBuffer:        100,
		RollingBufferRunes: 300,
	}
}
