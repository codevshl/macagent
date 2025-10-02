// Package config: centralized runtime configuration (load/save/defaults).

package config

import "time"

type Config struct {
	// Transport (iPhone)
	ServerURL         string
	ConnectTimeout    time.Duration
	HeartbeatInterval time.Duration

	// Local ingest (SwiftAgent → Go)
	IngestAddr  string // e.g., "127.0.0.1:8787"
	IngestPath  string // e.g., "/ingest"
	IngestToken string // optional shared secret; empty = disabled

	// Events
	EventBuffer int

	// Context
	RollingBufferRunes int
}

func Default() Config {
	return Config{
		ServerURL:          "ws://127.0.0.1:8080/stream",
		ConnectTimeout:     3 * time.Second,
		HeartbeatInterval:  2 * time.Second,
		IngestAddr:         "127.0.0.1:8787",
		IngestPath:         "/ingest",
		IngestToken:        "", // set later for hardening
		EventBuffer:        100,
		RollingBufferRunes: 300,
	}
}
