// Package events: types and helpers for context sync control messages.
package events

import "encoding/json"

// ContextSyncRequest asks the Mac to send a snapshot of recent text.
type ContextSyncRequest struct {
	Type string `json:"type"` // "context_sync_request"
	// You can add fields later, e.g., desired window size.
}

// ContextSync is the Mac's reply with a snapshot and caret.
type ContextSync struct {
	Type      string `json:"type"`      // "context_sync"
	Seq       uint64 `json:"seq"`       // optional monotonic id for reply
	Timestamp int64  `json:"timestamp"` // epoch millis

	Text  string `json:"text"`
	Caret int    `json:"caret"`
}

// MarshalContextSync wraps the snapshot in an Envelope for transport.
func MarshalContextSync(cs ContextSync) ([]byte, error) {
	cs.Type = "context_sync"
	body, err := json.Marshal(cs)
	if err != nil {
		return nil, err
	}
	env := Envelope{Type: cs.Type, Body: body}
	return json.Marshal(env)
}
