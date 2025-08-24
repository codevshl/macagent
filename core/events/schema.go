// Package events defines the wire-level event structures used across the agent.
// Main goal: a clean, minimal schema that Stage 1 can use now and Stage 2 can extend later.

package events

// High-level explanation:
// - KeystrokeEvent is what main.go sends today
// - Action is constrained to a small set so receivers can switch efficiently

// Action indicates what kind of key activity happened.
type Action string

const (
	ActionDown   Action = "down"
	ActionUp     Action = "up"
	ActionRepeat Action = "repeat"
)

// KeystrokeEvent is the unit sent to the iPhone receiver.
// It is already enriched with a Seq and Timestamp by the sender.
type KeystrokeEvent struct {
	Type      string `json:"type"`      // always "keystroke" for this struct
	Seq       uint64 `json:"seq"`       // monotonic sequence
	Timestamp int64  `json:"timestamp"` // epoch millis

	// Key fields
	Code      string   `json:"code"`                // physical key code label, e.g., "KeyA", "Backspace"
	Char      string   `json:"char,omitempty"`      // resulting character if any after layout, e.g., "a"
	Modifiers []string `json:"modifiers,omitempty"` // active modifiers, e.g., ["shift","cmd"]
	Action    Action   `json:"action"`              // down | up | repeat
}

// NewKeystroke constructs a KeystrokeEvent with type set.
// Caller must still set Seq and Timestamp.
func NewKeystroke(code, char string, mods []string, act Action) KeystrokeEvent {
	return KeystrokeEvent{
		Type:      "keystroke",
		Code:      code,
		Char:      char,
		Modifiers: mods,
		Action:    act,
	}
}
