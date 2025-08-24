// Package context: sync provider to answer context_sync requests from phone.
package context

type SyncProvider struct {
	Buf *Buffer
}

type Snapshot struct {
	Text  string
	Caret int
}

func NewSyncProvider(buf *Buffer) *SyncProvider {
	return &SyncProvider{Buf: buf}
}

// Current returns a snapshot of the rolling buffer.
func (s *SyncProvider) Current() Snapshot {
	text, caret := s.Buf.Snapshot()
	return Snapshot{Text: text, Caret: caret}
}
