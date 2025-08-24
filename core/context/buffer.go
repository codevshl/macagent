// Package context: rolling text buffer that mirrors recent typing.
// Keeps a bounded window for quick resyncs to the phone.
package context

import "sync"

type Buffer struct {
	mu       sync.RWMutex
	data     []rune
	maxRunes int
	// caret is index into data (0..len)
	caret int
}

func NewBuffer(maxRunes int) *Buffer {
	if maxRunes <= 0 {
		maxRunes = 300
	}
	return &Buffer{maxRunes: maxRunes, data: make([]rune, 0, maxRunes)}
}

// Append adds printable runes at the current caret and advances caret.
func (b *Buffer) Append(s string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r := []rune(s)
	// insert at caret
	left := append([]rune(nil), b.data[:b.caret]...)
	right := append([]rune(nil), b.data[b.caret:]...)
	b.data = append(left, append(r, right...)...)
	b.caret += len(r)
	b.trimHeadIfNeeded()
}

// Backspace removes one rune to the left of caret if available.
func (b *Buffer) Backspace() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.caret == 0 || len(b.data) == 0 {
		return
	}
	left := append([]rune(nil), b.data[:b.caret-1]...)
	right := append([]rune(nil), b.data[b.caret:]...)
	b.data = append(left, right...)
	b.caret--
}

// MoveCaret moves caret by delta (can be negative). Clamped to [0,len].
func (b *Buffer) MoveCaret(delta int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.caret += delta
	if b.caret < 0 {
		b.caret = 0
	} else if b.caret > len(b.data) {
		b.caret = len(b.data)
	}
}

// Snapshot returns the current visible window and caret index relative to it.
func (b *Buffer) Snapshot() (text string, caret int) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return string(b.data), b.caret
}

// Reset replaces buffer with given content and caret.
func (b *Buffer) Reset(text string, caret int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data = []rune(text)
	if caret < 0 {
		caret = 0
	}
	if caret > len(b.data) {
		caret = len(b.data)
	}
	b.caret = caret
	b.trimHeadIfNeeded()
}

// trimHeadIfNeeded drops oldest runes if over capacity, preserving caret position.
func (b *Buffer) trimHeadIfNeeded() {
	if len(b.data) <= b.maxRunes {
		return
	}
	over := len(b.data) - b.maxRunes
	b.data = b.data[over:]
	b.caret -= over
	if b.caret < 0 {
		b.caret = 0
	}
}
