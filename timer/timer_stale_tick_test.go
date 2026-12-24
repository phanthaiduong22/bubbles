package timer

import (
	"testing"
	"time"
)

func TestTimerTickAcrossPause(t *testing.T) {
	m := New(3 * time.Second)
	old := TickMsg{ID: m.ID(), tag: m.tag}
	m, _ = m.Update(m.Stop()())
	m, _ = m.Update(m.Start()())
	current := TickMsg{ID: m.ID(), tag: m.tag}
	m, cmd := m.Update(old)
	if m.Timeout != 3*time.Second || cmd != nil {
		t.Fatal("stale tick advanced the resumed timer")
	}
	m, _ = m.Update(current)
	if m.Timeout != 2*time.Second {
		t.Fatal("expected one tick after resuming")
	}
}
