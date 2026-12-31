package main

import (
	"archive/zip"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func preview(a *Reader, name string) {
	a.draw()
	dir := os.Getenv("PREVIEWS")
	if dir != "" {
		f, e := os.Create(filepath.Join(dir, name+".png"))
		if e == nil {
			png.Encode(f, a.canvas)
			f.Close()
		}
	}
}
func TestKindleFiles(t *testing.T) {
	dir := os.Getenv("KINDLE_BOOKS")
	if dir == "" {
		t.Skip("no local books")
	}
	books := findPalm(dir)
	if len(books) == 0 {
		t.Skip("no supported books")
	}
	for _, b := range books {
		a := New(1072, 1448)
		a.open(b)
		if len(a.pages) < 2 || a.err != "" {
			t.Errorf("%s: %v", filepath.Ext(b.File), a.err)
			continue
		}
		a.draw()
		a.page = len(a.pages) / 2
		a.draw()
		a.page = len(a.pages) - 1
		a.draw()
		t.Logf("%s: %d pages, first/middle/last rendered", filepath.Ext(b.File), len(a.pages))
	}
}
func TestFlow(t *testing.T) {
	t.Run("PIN", func(t *testing.T) {
		t.Chdir(t.TempDir())
		a := New(1072, 1448)
		a.view = "pair"
		a.remote.pin = "123456"
		preview(a, "pin-exemplo")
		a.touch(870, 72)
		if a.view != "home" || a.remote.pin != "" {
			t.Fatal("cancel")
		}
		a.view = "pair"
		a.receive(Result{op: "approve", cycle: a.remote.cycle, Connected: true})
		if a.view != "home" || !a.remote.active {
			t.Fatal("no book selected")
		}
		a.open(a.books[0])
		a.exitBook()
		if !a.remote.active || a.view != "home" {
			t.Fatal("lost pairing")
		}
	})
	t.Chdir(t.TempDir())
	os.Mkdir("livros", 0700)
	a := New(1072, 1448)
	preview(a, "estante")
	a.touch(124, 432)
	if len(a.pages) < 2 {
		t.Fatal(a.err)
	}
	preview(a, "leitura")
	a.touch(830, 1350)
	if !a.playing {
		t.Fatal("play")
	}
	a.tick(a.due)
	if a.page != 1 {
		t.Fatal("advance")
	}
	a.tick(a.last.Add(45 * time.Second))
	if a.playing {
		t.Fatal("sleep")
	}
	a.view = "settings"
	preview(a, "opcoes")
	a.view = "read"
	a.remote.active = true
	var cmd Result
	cmd.OpForTest()
	a.receive(cmd)
	a.receive(cmd)
	if a.page != 2 {
		t.Fatal("phone")
	}
	a.exitBook()
	a = New(1072, 1448)
	a.open(a.books[0])
	if a.page != 2 {
		t.Fatal("saved page")
	}
	a.page = len(a.pages) - 2
	a.play(true)
	a.move(1)
	if a.playing {
		t.Fatal("end")
	}
}
func (r *Result) OpForTest() {
	r.op = "poll"
	r.Cmd = &struct {
		Seq, Value int
		Action     string
	}{1, 0, "next"}
}
func TestEpub(t *testing.T) {
	t.Chdir(t.TempDir())
	f, _ := os.Create("test.epub")
	z := zip.NewWriter(f)
	add := func(n, s string) { w, _ := z.Create(n); w.Write([]byte(s)) }
	add("META-INF/container.xml", "<container><rootfiles><rootfile full-path='O/content.opf'/></rootfiles></container>")
	add("O/content.opf", "<package><manifest><item id='c' href='p.xhtml'/></manifest><spine><itemref idref='c'/></spine></package>")
	add("O/p.xhtml", "<html><body><p>Maré</p><script>no</script><p>Verão</p></body></html>")
	z.Close()
	f.Close()
	s, e := epub("test.epub")
	if e != nil || strings.Join(strings.Fields(s), " ") != "Maré Verão" {
		t.Fatal(e)
	}
}
