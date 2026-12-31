package main

import (
	"testing"
	"time"
)

func TestPace(t *testing.T) {
	a := &Reader{Settings: Settings{Seconds: 45, Minutes: 30}, kindle: true, ready: true, view: "read", remote: Remote{active: true}, turnKey: func(bool) bool { return true }}
	now := time.Now()
	a.setPace(true, now)
	turn := func(s int, n bool) { now = now.Add(time.Duration(s) * time.Second); a.manualTurn(n, now) }
	turn(2, true)
	turn(195, true)
	turn(20, false)
	if a.paceState() != 0 || a.playing {
		t.Fatal("invalid samples")
	}
	turn(32, true)
	turn(156, true)
	if a.playing || a.paceState() != 2 {
		t.Fatal("started early")
	}
	turn(37, true)
	if !a.playing || a.Seconds != 37 || a.paceState() != 3 || a.until.IsZero() {
		t.Fatal("median")
	}
	turn(18, true)
	if a.Seconds >= 37 {
		t.Fatal("slow")
	}
	prior := a.Seconds
	a.tick(a.due)
	if a.Seconds != prior {
		t.Fatal("automatic turn sampled")
	}
	now = a.pace.since
	turn(5, false)
	if a.Seconds <= prior {
		t.Fatal("fast")
	}
	a.play(false)
	if a.paceState() != -1 || a.playing {
		t.Fatal("did not pause")
	}
	a.setPace(true, now)
	a.turnKey = func(bool) bool { return false }
	turn(25, true)
	if a.ready || a.paceState() != -1 {
		t.Fatal("lost reader")
	}
}
