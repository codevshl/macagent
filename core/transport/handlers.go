// Package transport: handler contracts for inbound control messages.
package transport

import _ "macagent/core/events"

// Handlers defines callbacks for control messages received from phone.
type Handlers interface {
	OnContextSyncRequest()
	// Add more later, e.g., OnConfigUpdate(...), OnPause(), etc.
}

// NoopHandlers is a safe default.
type NoopHandlers struct{}

func (NoopHandlers) OnContextSyncRequest() {}
