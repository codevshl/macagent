// Package events also provides a simple monotonic sequence for outgoing messages.
// Main goal: provide a threadsafe counter that can be used anywhere in the sender.

package events

import "sync/atomic"

var globalSeq uint64

// NextSeq returns the next monotonic sequence number, starting at 1.
func NextSeq() uint64 {
	return atomic.AddUint64(&globalSeq, 1)
}
