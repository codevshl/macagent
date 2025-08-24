// Package config: compile-time tunables and keys.
// Keep only constants (no state) to maintain separation of concerns.
package config

const (
	AppName         = "MacAgent"
	DefaultLogLevel = "info"

	// Bonjour service type (future use if you add ZeroConf)
	BonjourServiceType = "_macagent._tcp"
)
