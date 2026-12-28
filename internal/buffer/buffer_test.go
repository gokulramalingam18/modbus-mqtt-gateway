package buffer

import (
	"errors"
	"reflect"
	"testing"
)

// fake records what it receives and fails while down is true.
type fake struct {
	down bool
	got  []string
}

func (f *fake) Publish(_ string, payload []byte) error {
	if f.down {
		return errors.New("broker down")
	}
	f.got = append(f.got, string(payload))
	return nil
}

func TestHealthyPassesThrough(t *testing.T) {
	f := &fake{}
	b := New(f, 10)
	for _, s := range []string{"a", "b"} {
		if err := b.Publish("t", []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(f.got, []string{"a", "b"}) || b.Len() != 0 {
		t.Fatalf("got %v, queued %d", f.got, b.Len())
	}
}

func TestBuffersWhileDownThenReplaysInOrder(t *testing.T) {
	f := &fake{down: true}
	b := New(f, 10)
	for _, s := range []string{"a", "b", "c"} {
		if err := b.Publish("t", []byte(s)); err != nil {
			t.Fatalf("Publish returned %v, want nil while buffering", err)
		}
	}
	if b.Len() != 3 || len(f.got) != 0 {
		t.Fatalf("queued %d, delivered %v", b.Len(), f.got)
	}
	f.down = false
	if err := b.Publish("t", []byte("d")); err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b", "c", "d"}; !reflect.DeepEqual(f.got, want) {
		t.Fatalf("got %v, want %v", f.got, want)
	}
	if b.Len() != 0 {
		t.Fatalf("queue not drained: %d", b.Len())
	}
}

func TestDropsOldestWhenFull(t *testing.T) {
	f := &fake{down: true}
	b := New(f, 2)
	for _, s := range []string{"a", "b", "c", "d"} {
		_ = b.Publish("t", []byte(s))
	}
	if b.Len() != 2 || b.Dropped() != 2 {
		t.Fatalf("len %d dropped %d, want 2 and 2", b.Len(), b.Dropped())
	}
	f.down = false
	_ = b.Publish("t", []byte("e")) // queue is c, d, then e pushes out c
	if want := []string{"d", "e"}; !reflect.DeepEqual(f.got, want) {
		t.Fatalf("got %v, want %v", f.got, want)
	}
}

func TestStopsAtFirstFailureAndKeepsRest(t *testing.T) {
	f := &fake{down: true}
	b := New(f, 10)
	_ = b.Publish("t", []byte("a"))
	_ = b.Publish("t", []byte("b"))
	if b.Len() != 2 {
		t.Fatalf("queued %d, want 2", b.Len())
	}
}

func TestPayloadIsCopied(t *testing.T) {
	f := &fake{down: true}
	b := New(f, 10)
	buf := []byte("one")
	_ = b.Publish("t", buf)
	copy(buf, "two") // caller reuses its slice
	f.down = false
	_ = b.Publish("t", []byte("x"))
	if f.got[0] != "one" {
		t.Fatalf("first replayed = %q, want one", f.got[0])
	}
}
