// Package control: runtime toggles and feature gates.
package control

import "sync/atomic"

type Toggle struct {
	enabled atomic.Bool
}

func NewToggle(defaultOn bool) *Toggle {
	t := &Toggle{}
	t.enabled.Store(defaultOn)
	return t
}

func (t *Toggle) Enable()  { t.enabled.Store(true) }
func (t *Toggle) Disable() { t.enabled.Store(false) }
func (t *Toggle) On() bool { return t.enabled.Load() }
