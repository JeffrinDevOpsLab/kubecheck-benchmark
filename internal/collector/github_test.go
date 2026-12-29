package collector

import (
	"testing"
)

func TestCapture(t *testing.T) {
	m := message{ID: 1, Commit: "a", Submitted: "2026-01-01"}
	m.User.Login = "bot"
	later := m
	later.ID = 2
	later.Submitted = "2026-01-02"
	if first([]message{later, m}, "bot", "a").ID != 1 || first([]message{m}, "bot", "b").ID != 0 {
		t.Fatal("review selection")
	}
}
