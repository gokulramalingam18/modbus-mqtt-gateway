// Package buffer wraps a Publisher so that messages are not lost while the
// broker is unreachable. Failed messages wait in a bounded queue and are sent,
// oldest first, as soon as publishing works again.
package buffer

import (
	"log/slog"
	"sync"
)

// Publisher publishes one message (same shape as gateway.Publisher).
type Publisher interface {
	Publish(topic string, payload []byte) error
}

type message struct {
	topic   string
	payload []byte
}

// Buffered is a Publisher with a bounded in-memory queue.
type Buffered struct {
	next Publisher
	max  int

	mu      sync.Mutex
	queue   []message
	dropped uint64
}

// New returns a Buffered that holds at most max messages. When the queue is
// full, the oldest message is dropped so memory use stays bounded.
func New(next Publisher, max int) *Buffered {
	if max < 1 {
		max = 1
	}
	return &Buffered{next: next, max: max}
}

// Publish queues the message, then tries to send the whole queue in order.
// It stops at the first failure and keeps the rest for the next call. It
// returns nil even when the broker is down, because the message is safely
// queued; the problem is logged instead.
func (b *Buffered) Publish(topic string, payload []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Copy the payload: the caller may reuse its slice.
	b.queue = append(b.queue, message{topic: topic, payload: append([]byte(nil), payload...)})
	if len(b.queue) > b.max {
		b.queue = b.queue[1:]
		b.dropped++
		slog.Warn("buffer full, dropped oldest message", "dropped_total", b.dropped)
	}

	backlog := len(b.queue)
	sent := 0
	for len(b.queue) > 0 {
		m := b.queue[0]
		if err := b.next.Publish(m.topic, m.payload); err != nil {
			slog.Warn("broker unavailable, message buffered", "queued", len(b.queue), "err", err)
			return nil
		}
		b.queue = b.queue[1:]
		sent++
	}
	if backlog > 1 {
		slog.Info("buffer drained", "replayed", sent)
	}
	return nil
}

// Len returns how many messages are waiting.
func (b *Buffered) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.queue)
}

// Dropped returns how many messages were discarded because the queue was full.
func (b *Buffered) Dropped() uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.dropped
}
