package main

import (
	"sort"
	"time"
)

// Only count manual page-forward requests accepted while the reader is
// active. An automatic turn is never evidence of how quickly a person read.
type paceTracker struct {
	enabled bool
	since   time.Time
	samples []int
}

func (a *Reader) paceState() int {
	if !a.pace.enabled {
		return -1
	}
	return min(3, len(a.pace.samples))
}

func (a *Reader) setPace(enable bool, now time.Time) {
	a.play(false)
	a.pace = paceTracker{enabled: enable && a.ready && a.kindle && a.remote.active, since: now}
}

func (a *Reader) manualTurn(forward bool, now time.Time) {
	p := &a.pace
	a.move(map[bool]int{true: 1, false: -1}[forward])
	if !a.ready || !p.enabled {
		return
	}
	elapsed := now.Sub(p.since)
	p.since = now
	if !forward {
		// A quick return immediately after an automatic turn asks for more time.
		if a.playing && elapsed >= 0 && elapsed <= 8*time.Second {
			a.Seconds = min(180, a.Seconds+max(2, a.Seconds/10))
			a.interval()
		}
		return
	}
	if elapsed < 8*time.Second || elapsed > 180*time.Second {
		return
	}
	seconds := int(elapsed.Round(time.Second) / time.Second)
	if a.playing {
		// An early manual advance gently shortens the next interval.
		if seconds < a.Seconds {
			a.Seconds = max(8, max(a.Seconds-a.Seconds/6, (a.Seconds*3+seconds)/4))
			a.interval()
		}
		return
	}
	p.samples = append(p.samples, seconds)
	if len(p.samples) == 3 {
		sort.Ints(p.samples)
		a.Seconds = p.samples[1]
		a.play(true)
	}
}
