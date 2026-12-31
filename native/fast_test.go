package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestImmediateAckAndIdleTraffic(t *testing.T) {
	old := client
	defer func() { client = old }()
	requests := make(chan map[string]any, 1)
	replies := make(chan string, 1)
	client = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var m map[string]any
		if err := json.NewDecoder(req.Body).Decode(&m); err != nil {
			return nil, err
		}
		requests <- m
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(<-replies))}, nil
	})}
	keys := 0
	a := &Reader{kindle: true, ready: true, view: "read", Settings: Settings{Seconds: 45, Minutes: 30},
		remote: Remote{id: "test", active: true, ch: make(chan Result, 1)}, turnKey: func(bool) bool { keys++; return true }}
	step := func(reply string) map[string]any {
		t.Helper()
		replies <- reply
		a.poll(time.Now())
		select {
		case result := <-a.remote.ch:
			a.receive(result)
			return <-requests
		case <-time.After(time.Second):
			t.Fatal("unexpected wait")
			return nil
		}
	}
	const idle = `{"connected":true,"listening":true}`
	const next = `{"connected":true,"listening":true,"cmd":{"seq":1,"action":"next"}}`
	first := step(idle)
	if first["listen"] != true || first["state"] == nil {
		t.Fatal("reader not listening")
	}
	if step(next)["state"] != nil || keys != 1 {
		t.Fatal("redundant write or missed command")
	}
	ack := step(next)
	if ack["after"] != float64(1) || ack["state"].(map[string]any)["seq"] != float64(1) || keys != 1 {
		t.Fatal("ack or duplicate")
	}
	a.ready = false
	if step(idle)["listen"] != nil {
		t.Fatal("listening outside reader")
	}
}
