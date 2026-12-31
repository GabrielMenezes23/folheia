package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestSessionTransfer(t *testing.T) {
	// Use the test executable itself as the temporary controller. It never
	// opens a real display or contacts the web service.
	if os.Getenv("TEST_CHILD_MODE") != "" {
		a, err := readControl(os.Stdin)
		if err != nil || !a.kindle || !a.remote.active || a.ready || a.playing ||
			a.view != "read" || a.Seconds != 55 || a.Minutes != 15 ||
			a.remote.id != strings.Repeat("a", 48) || a.remote.key != strings.Repeat("b", 48) {
			os.Exit(2)
		}
		if os.Getenv("TEST_CHILD_MODE") == "ok" {
			os.Stdout.Write([]byte{1})
		}
		os.Exit(0)
	}
	cmd := func(mode string) *exec.Cmd {
		c := exec.Command(os.Args[0], "-test.run=^TestSessionTransfer$")
		c.Env = append(os.Environ(), "TEST_CHILD_MODE="+mode)
		return c
	}
	a := &Reader{kindle: true, Settings: Settings{Seconds: 55, Minutes: 15}, remote: Remote{id: strings.Repeat("a", 48), key: strings.Repeat("b", 48)}}
	if a.transfer(cmd("ok"), 3*time.Second) == nil {
		t.Fatal("unapproved")
	}
	a.remote.active = true
	if a.transfer(cmd("fail"), 3*time.Second) == nil || !a.remote.active || a.remote.id == "" {
		t.Fatal("missing acknowledgment")
	}
	if err := a.transfer(cmd("ok"), 3*time.Second); err != nil {
		t.Fatal(err)
	}
	if a.remote.active || a.remote.key != "" || a.remote.id != "" {
		t.Fatal("launcher kept ownership")
	}
	a.disconnect()
	if _, err := readControl(strings.NewReader("{}")); err == nil {
		t.Fatal("bad session")
	}
}

func TestSharedKindleWindow(t *testing.T) {
	ok, id := windowTags("L:A_N:application_PC:T_ID:com.lab126.KPPMainApp")
	if !ok || !sharedWindow(id) || readerID(id) {
		t.Fatal("KPP must require activeApp")
	}
	if !readerID("app://com.lab126.booklet.reader/mnt/us/documents/example") {
		t.Fatal("reader URI")
	}
	if appID("app://com.lab126.booklet.reader/mnt/us/documents/example") != "com.lab126.booklet.reader" {
		t.Fatal("unfiltered metadata")
	}
	if sharedWindow("com.lab126.store") || readerID("app://com.lab126.booklet.home") {
		t.Fatal("not a book")
	}
}
