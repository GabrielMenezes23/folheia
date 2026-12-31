package main

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestPairDemo(t *testing.T) {
	testPair(t, false)
}
func TestPairAmazon(t *testing.T) {
	testPair(t, true)
}
func testPair(t *testing.T, kindle bool) {
	if os.Getenv("TEST_FOLHEIA") != "yes" {
		t.Skip("live test disabled")
	}
	t.Chdir(t.TempDir())
	cert, err := os.ReadFile(os.Getenv("TEST_CA"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("cacert.pem", cert, 0600); err != nil {
		t.Fatal(err)
	}
	initClient()
	a := newScreen(1072, 1448)
	a.kindle = kindle
	if !kindle {
		a.books = library()
	}
	receive := func() {
		select {
		case x := <-a.remote.ch:
			if x.Error != "" {
				t.Fatal(x.op, x.Error)
			}
			a.receive(x)
		case <-time.After(12 * time.Second):
			t.Fatal("timed out")
		}
	}
	a.pair()
	receive()
	defer func() { send(map[string]any{"op": "close", "id": a.remote.id, "key": a.remote.key}) }()
	if len(a.remote.pin) != 6 {
		t.Fatal("no pin")
	}
	time.Sleep(time.Second)
	p := send(map[string]any{"op": "join", "pin": a.remote.pin})
	if p.Error != "" {
		t.Fatal("join", p.Error)
	}
	for attempt := 0; attempt < 4 && a.remote.confirm == ""; attempt++ {
		time.Sleep(1400 * time.Millisecond)
		a.request("poll")
		receive()
	}
	if len(p.Confirm) != 4 || a.remote.confirm != p.Confirm || a.remote.active {
		t.Fatal("approval", len(p.Confirm), len(a.remote.confirm), a.remote.active)
	}
	a.request("approve")
	receive()
	if !a.remote.active {
		t.Fatal("pairing")
	}
	if kindle {
		var buf bytes.Buffer
		if err := json.NewEncoder(&buf).Encode(handoff{a.remote.id, a.remote.key, a.Seconds, a.Minutes}); err != nil {
			t.Fatal(err)
		}
		controller, err := readControl(&buf)
		if err != nil {
			t.Fatal(err)
		}
		a = controller
	} else if a.view != "home" {
		t.Fatal("expected shelf")
	}
	time.Sleep(1400 * time.Millisecond)
	if blocked := send(map[string]any{"op": "send", "id": p.ID, "key": p.Key, "seq": 1, "action": "next", "value": nil}); blocked.Error != "wait" {
		t.Fatal("shelf accepted command", blocked.Error)
	}
	if kindle {
		// Simulate detection and count calls. No device input in this test.
		a.ready = true
		a.turnKey = func(next bool) bool {
			if next {
				a.page++
			}
			return true
		}
	} else {
		a.open(a.books[len(a.books)-2])
	}
	a.request("poll")
	receive()
	time.Sleep(1400 * time.Millisecond)
	cmd := send(map[string]any{"op": "send", "id": p.ID, "key": p.Key, "seq": 1, "action": "next", "value": nil})
	if cmd.Error != "" {
		t.Fatal(cmd.Error)
	}
	for attempt := 0; attempt < 4 && a.page == 0; attempt++ {
		time.Sleep(1400 * time.Millisecond)
		a.request("poll")
		receive()
	}
	if a.page != 1 {
		t.Fatal("command not received")
	}
	a.request("poll")
	receive()
	if a.page != 1 {
		t.Fatal("replay")
	}
}
