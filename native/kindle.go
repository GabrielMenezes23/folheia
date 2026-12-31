package main

import (
	"context"
	"encoding/binary"
	"github.com/jezek/xgb"
	x "github.com/jezek/xgb/xproto"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Scope the optional controller to the focused reader window. No document,
// screen image, book metadata, account access, or arbitrary key input.
func readerID(s string) bool {
	switch appID(s) {
	case "com.lab126.booklet.reader", "com.lab126.reader", "com.lab126.krpp", "com.lab126.kppreader", "com.amazon.kindle.reader", "com.lab126.pdfreader", "com.lab126.booklet.pdfreader":
		return true
	}
	return false
}
func windowTags(s string) (bool, string) {
	var layer, kind, id string
	for _, field := range strings.Split(strings.TrimRight(s, "\x00"), "_") {
		k, v, ok := strings.Cut(field, ":")
		if !ok {
			continue
		}
		switch k {
		case "L":
			layer = v
		case "N":
			kind = v
		case "ID":
			id = v
		}
	}
	return layer == "A" && (kind == "application" || kind == "reader"), id
}

var systemID = regexp.MustCompile(`^com\.(?:lab126|amazon)\.[a-zA-Z.]{1,40}$`)

type KindleWindow struct {
	c             *xgb.Conn
	root          x.Window
	active, title x.Atom
	up, down      x.Keycode
	lastTag       string
}

func (k *KindleWindow) property(win x.Window, atom x.Atom) []byte {
	if atom == 0 {
		return nil
	}
	r, e := x.GetProperty(k.c, false, win, atom, x.AtomAny, 0, 128).Reply()
	if e != nil || r == nil {
		return nil
	}
	return r.Value
}
func (k *KindleWindow) note(kind string) {
	if k.lastTag != kind {
		trace("leitor: %s", kind)
		k.lastTag = kind
	}
}

// Optional second check for versions that use one common application shell.
// Compare only the application id. Discard the rest of the response.
func appID(s string) string {
	s = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "app://")
	if cut := strings.IndexAny(s, "/? :"); cut >= 0 {
		s = s[:cut]
	}
	if systemID.MatchString(s) || s == "app.folheia.reader" {
		return s
	}
	return ""
}

func foregroundApp() string {
	ctx, cancel := context.WithTimeout(context.Background(), 450*time.Millisecond)
	defer cancel()
	data, e := exec.CommandContext(ctx, "lipc-get-prop", "com.lab126.appmgrd", "activeApp").Output()
	if e != nil {
		return ""
	}
	return appID(string(data))
}

func restoreDisplay() {
	id := foregroundApp()
	trace("após fechar o PIN, aplicativo=%s", id)
	switch id {
	case "app.folheia.reader", "com.lab126.scriptlet", "com.lab126.booklet.scriptlet":
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		e := exec.CommandContext(ctx, "lipc-set-prop", "com.lab126.appmgrd", "start", "app://com.lab126.booklet.home").Run()
		trace("retorno à tela inicial solicitado=%t", e == nil)
	}
	if !readerID(id) {
		refreshPanel()
	}
}

func sharedWindow(id string) bool {
	switch strings.ToLower(id) {
	case "com.lab126.kpp", "com.lab126.kindle", "com.lab126.kppmain", "com.lab126.kppmainapp", "com.lab126.kppapp", "com.lab126.framework", "":
		return true
	}
	return false
}
func (k *KindleWindow) target() x.Window {
	focus, err := x.GetInputFocus(k.c).Reply()
	if err != nil || focus == nil || focus.Focus == 0 {
		k.note("sem foco")
		return 0
	}
	win := focus.Focus
	var active x.Window
	if raw := k.property(k.root, k.active); len(raw) == 4 {
		active = x.Window(binary.LittleEndian.Uint32(raw))
	}
	if win == 1 || win == k.root {
		win = active
	}
	if win < 2 || win == k.root {
		k.note("sem janela")
		return 0
	}
	for i := 0; i < 6; i++ {
		name := k.property(win, k.title)
		if !strings.HasPrefix(string(name), "L:") {
			fallback := k.property(win, x.AtomWmName)
			if len(fallback) > 0 {
				name = fallback
			}
		}
		app, id := windowTags(string(name))
		if app {
			if active > 1 && active != win && active != focus.Focus {
				k.note("foco divergente")
				return 0
			}
			if readerID(id) {
				k.note("janela do livro")
				return win
			}
			if sharedWindow(id) {
				current := foregroundApp()
				if readerID(current) {
					k.note("aplicativo de leitura")
					return win
				}
				k.note("janela compartilhada, aplicativo=" + current)
				return 0
			}
			if systemID.MatchString(id) {
				k.note("fora do livro, aplicativo " + id)
			} else {
				k.note("fora do livro")
			}
			return 0
		}
		if len(name) > 0 {
			k.note("janela secundária")
			return 0
		}
		tree, e := x.QueryTree(k.c, win).Reply()
		if e != nil || tree == nil || tree.Parent == k.root || tree.Parent < 2 {
			break
		}
		win = tree.Parent
	}
	k.note("janela sem identificação")
	return 0
}
func (k *KindleWindow) lookup() {
	setup := x.Setup(k.c)
	n := int(setup.MaxKeycode) - int(setup.MinKeycode) + 1
	if n <= 0 || n > 255 {
		return
	}
	result, e := x.GetKeyboardMapping(k.c, setup.MinKeycode, byte(n)).Reply()
	if e != nil || result == nil || result.KeysymsPerKeycode == 0 {
		return
	}
	step := int(result.KeysymsPerKeycode)
	for i := 0; i < len(result.Keysyms); i += step {
		code := setup.MinKeycode + x.Keycode(i/step)
		switch result.Keysyms[i] {
		case 0xff55:
			k.up = code
		case 0xff56:
			k.down = code
		}
	}
	trace("teclas de página disponíveis=%t", k.up != 0 && k.down != 0)
}
func (k *KindleWindow) turn(next bool) bool {
	code := k.up
	if next {
		code = k.down
	}
	win := k.target()
	if code == 0 || win == 0 {
		return false
	}
	ev := x.KeyPressEvent{Root: k.root, Event: win, SameScreen: true, Detail: code, Time: x.TimeCurrentTime}
	if e := x.SendEventChecked(k.c, false, win, x.EventMaskKeyPress, string(ev.Bytes())).Check(); e != nil {
		trace("erro ao enviar página")
		return false
	}
	release := x.KeyReleaseEvent(ev)
	ok := x.SendEventChecked(k.c, false, win, x.EventMaskKeyRelease, string(release.Bytes())).Check() == nil
	if ok {
		trace("tecla de página enviada")
	}
	return ok
}
func (a *Reader) followKindle(c *xgb.Conn, screen *x.ScreenInfo) error {
	intern := func(which string) x.Atom {
		r, err := x.InternAtom(c, true, uint16(len(which)), which).Reply()
		if err != nil || r == nil {
			return 0
		}
		return r.Atom
	}
	k := &KindleWindow{c: c, root: screen.Root, active: intern("_NET_ACTIVE_WINDOW"), title: intern("_NET_WM_NAME")}
	k.lookup()
	a.turnKey = k.turn
	a.view = "read"
	start := time.Now()
	lastBook := start
	heartbeat := start
	var lastWindow x.Window
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	trace("controle iniciado, aguardando o livro")
	defer trace("controle encerrado")
	for a.remote.active {
		select {
		case result := <-a.remote.ch:
			if result.Error == "" {
				heartbeat = time.Now()
			}
			a.receive(result)
			// Publish the processed sequence immediately, even before the next
			// foreground check. Every turn still checks focus in k.turn.
			if a.remote.active && result.Error == "" {
				a.poll(time.Now())
			}
		case <-tick.C:
			now := time.Now()
			if now.Sub(start) > time.Hour || now.Unix()-start.Unix() >= 3600 || now.Sub(lastBook) > 3*time.Minute || now.Unix()-heartbeat.Unix() > 30 {
				return nil
			}
			if now.Sub(heartbeat) > 5*time.Second {
				a.play(false)
			}
			win := k.target()
			can := win != 0 && k.up != 0 && k.down != 0
			if win != lastWindow || !can {
				a.play(false)
			}
			lastWindow = win
			if a.ready != can {
				a.ready = can
				a.remote.next = time.Time{}
			}
			if can {
				lastBook = now
				a.tick(now)
			}
			a.poll(now)
		}
	}
	return nil
}
