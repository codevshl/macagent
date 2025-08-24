// Package events: centralized JSON framing for outbound messages.
package events

import "encoding/json"

// Envelope keeps a stable shape if you add new event types later.
type Envelope struct {
	Type string          `json:"type"`
	Body json.RawMessage `json:"body"`
}

// MarshalKeystroke wraps KeystrokeEvent in an envelope.
func MarshalKeystroke(ev KeystrokeEvent) ([]byte, error) {
	// Ensure type is set
	ev.Type = "keystroke"
	body, err := json.Marshal(ev)
	if err != nil {
		return nil, err
	}
	env := Envelope{Type: ev.Type, Body: body}
	return json.Marshal(env)
}
