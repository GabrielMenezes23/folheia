package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestKindleControl(t *testing.T) {
	t.Chdir(t.TempDir())
	a := newScreen(1072, 1328)
	a.kindle = true
	a.view = "pair"
	a.remote.pin = "123456"
	preview(a, "parear-leitor")
	if a.remote.active || a.ready || a.playing {
		t.Fatal("initially enabled")
	}
	a.receive(Result{op: "approve", Connected: true})
	if !a.remote.active || a.view != "read" {
		t.Fatal("pairing")
	}
	var keys []string
	a.turnKey = func(next bool) bool {
		if next {
			keys = append(keys, "next")
		} else {
			keys = append(keys, "prev")
		}
		return true
	}
	command := func(seq int, action string) {
		c := Result{op: "poll"}
		c.Cmd = &struct {
			Seq, Value int
			Action     string
		}{seq, 0, action}
		a.receive(c)
	}
	command(1, "next")
	command(2, "play")
	if len(keys) != 0 || a.playing {
		t.Fatal("command while on shelf")
	}
	a.ready = true
	command(3, "next")
	command(3, "next")
	command(4, "prev")
	if strings.Join(keys, ",") != "next,prev" {
		t.Fatal("bad sequence")
	}
	command(5, "play")
	a.tick(a.due)
	command(6, "pause")
	if a.playing || len(keys) != 3 {
		t.Fatal("timer")
	}
	command(7, "play")
	a.ready = false
	a.tick(a.due)
	if len(keys) != 3 || a.playing {
		t.Fatal("book closed")
	}
	if _, err := os.Stat("leitura.json"); !os.IsNotExist(err) {
		t.Fatal("privacy")
	}
}
func TestAppIdentification(t *testing.T) {
	for _, name := range []string{"com.lab126.booklet.reader", "com.lab126.krpp", "app://com.lab126.kppReader"} {
		if !readerID(name) {
			t.Fatal(name)
		}
	}
	for _, name := range []string{"", "com.lab126.store", "com.lab126.home", "com.lab126.reader.qa", "app.folheia.reader", "com.lab126.reader.extra"} {
		if readerID(name) {
			t.Fatal(name)
		}
	}
	yes, id := windowTags("L:A_N:application_PC:T_ID:com.lab126.krpp")
	if !yes || !readerID(id) {
		t.Fatal("reader tag")
	}
	if ok, _ := windowTags("L:D_N:dialog_ID:com.lab126.krpp"); ok {
		t.Fatal("dialog")
	}
}
func TestToolbarSpace(t *testing.T) {
	t.Chdir(t.TempDir())
	a := New(1072, 1448)
	a.open(a.books[0])
	a.resize(1072, 1328)
	preview(a, "leitor-compacto")
	for _, h := range a.hit {
		if !h.Rectangle.In(a.canvas.Bounds()) {
			t.Fatal("clipped control")
		}
	}
	a.touch(520, 530)
	if a.view != "settings" {
		t.Fatal("middle tap")
	}
	a.draw()
	a.touch(880, 82)
	a.draw()
	a.touch(119, 64)
	if a.view != "home" {
		t.Fatal("couldn't leave book")
	}
	if bookTitle("Exemplo_ABC0123456789") != "Exemplo" {
		t.Fatal("title")
	}
}
func TestPayload(t *testing.T) {
	var r Result
	if err := json.Unmarshal([]byte("{\"cmd\":{\"seq\":1,\"action\":\"prev\"}}"), &r); err != nil || r.Cmd.Action != "prev" || r.Cmd.Seq != 1 {
		t.Fatal("command")
	}
}
