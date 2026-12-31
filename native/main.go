package main

import (
	"encoding/binary"
	"fmt"
	"github.com/jezek/xgb"
	x "github.com/jezek/xgb/xproto"
	"image"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

var diagnostics = log.New(io.Discard, "", log.Ltime)

func trace(format string, args ...any) { diagnostics.Printf(format, args...) }
func refreshPanel() {
	if runtime.GOOS == "linux" && runtime.GOARCH == "arm" {
		if e := exec.Command("/usr/sbin/eips", "-f").Run(); e != nil {
			trace("atualização e-ink: %v", e)
		}
	}
}

func pixels(img *image.Gray, bpp, pad int, big bool) ([]byte, int) {
	stride := ((img.Rect.Dx()*bpp + pad - 1) / pad) * (pad / 8)
	if bpp == 8 && stride == img.Stride {
		return img.Pix, stride
	}
	out := make([]byte, stride*img.Rect.Dy())
	for y := 0; y < img.Rect.Dy(); y++ {
		line := out[y*stride:]
		for j, v := range img.Pix[y*img.Stride : y*img.Stride+img.Rect.Dx()] {
			switch bpp {
			case 8:
				line[j] = v
			case 16:
				b := uint16(v)
				pix := (b>>3)<<11 | (b>>2)<<5 | (b >> 3)
				if big {
					binary.BigEndian.PutUint16(line[2*j:], pix)
				} else {
					binary.LittleEndian.PutUint16(line[2*j:], pix)
				}
			case 24:
				line[3*j] = v
				line[3*j+1] = v
				line[3*j+2] = v
			case 32:
				line[4*j] = v
				line[4*j+1] = v
				line[4*j+2] = v
				line[4*j+3] = v
			}
		}
	}
	return out, stride
}
func run() error {
	display := os.Getenv("DISPLAY")
	if display == "" {
		display = ":0"
	}
	if display[0] != ':' {
		return fmt.Errorf("Tela local indisponível")
	}
	c, err := xgb.NewConnDisplay(display)
	if err != nil {
		return err
	}
	defer c.Close()
	mode := ""
	if len(os.Args) == 2 {
		mode = os.Args[1]
	}
	if mode == "--control" {
		return controlSession(c, os.Stdin, os.Stdout)
	}
	return openWindow(c, mode == "--pin" || mode == "--kindle", mode == "--kindle")
}
func window(c *xgb.Conn, direct bool) error {
	return openWindow(c, direct, false)
}
func openWindow(c *xgb.Conn, direct, kindle bool) error {
	setup := x.Setup(c)
	screen := setup.DefaultScreen(c)
	w, h := int(screen.WidthInPixels), int(screen.HeightInPixels)
	trace("tela %dx%d, profundidade %d, limite %d", w, h, screen.RootDepth, setup.MaximumRequestLength)
	if w < 540 || w > 2000 || h < w || h > 2800 {
		return fmt.Errorf("Use a tela na vertical")
	}
	var bpp, pad int
	for _, f := range setup.PixmapFormats {
		if f.Depth == screen.RootDepth {
			bpp = int(f.BitsPerPixel)
			pad = int(f.ScanlinePad)
		}
	}
	if (bpp != 8 && bpp != 16 && bpp != 24 && bpp != 32) || pad == 0 {
		return fmt.Errorf("Tela incompatível")
	}
	win, err := x.NewWindowId(c)
	if err != nil {
		return err
	}
	mask := x.EventMaskExposure | x.EventMaskButtonPress | x.EventMaskButtonRelease | x.EventMaskStructureNotify | x.EventMaskVisibilityChange
	err = x.CreateWindowChecked(c, screen.RootDepth, win, screen.Root, 0, 0, uint16(w), uint16(h), 0, x.WindowClassInputOutput, screen.RootVisual, x.CwBackPixel|x.CwEventMask, []uint32{screen.WhitePixel, uint32(mask)}).Check()
	if err != nil {
		return err
	}
	defer func() {
		if err := x.DestroyWindowChecked(c, win).Check(); err == nil && kindle {
			trace("janela do PIN encerrada")
		}
	}()
	atom := func(s string) x.Atom {
		res, e := x.InternAtom(c, false, uint16(len(s)), s).Reply()
		if e != nil {
			return 0
		}
		return res.Atom
	}
	prop := func(at, typ x.Atom, s string) {
		x.ChangeProperty(c, x.PropModeReplace, win, at, typ, 8, uint32(len(s)), []byte(s))
	}
	title := "L:A_N:application_PC:T_ID:app.folheia.reader"
	prop(x.AtomWmName, x.AtomString, title)
	prop(x.AtomWmClass, x.AtomString, "folheia\x00Folheia\x00")
	prop(atom("_NET_WM_NAME"), atom("UTF8_STRING"), title)
	setAtom := func(key string, v x.Atom) {
		b := make([]byte, 4)
		xgb.Put32(b, uint32(v))
		x.ChangeProperty(c, x.PropModeReplace, win, atom(key), x.AtomAtom, 32, 1, b)
	}
	setAtom("_NET_WM_STATE", atom("_NET_WM_STATE_FULLSCREEN"))
	setAtom("_NET_WM_WINDOW_TYPE", atom("_NET_WM_WINDOW_TYPE_NORMAL"))
	var pid [4]byte
	xgb.Put32(pid[:], uint32(os.Getpid()))
	x.ChangeProperty(c, x.PropModeReplace, win, atom("_NET_WM_PID"), x.AtomCardinal, 32, 1, pid[:])
	// ICCCM input hints, like a normal GTK application window.
	hints := make([]byte, 9*4)
	xgb.Put32(hints, 3)
	xgb.Put32(hints[4:], 1)
	xgb.Put32(hints[8:], 1)
	x.ChangeProperty(c, x.PropModeReplace, win, x.AtomWmHints, x.AtomWmHints, 32, 9, hints)
	del := atom("WM_DELETE_WINDOW")
	setAtom("WM_PROTOCOLS", del)
	gc, err := x.NewGcontextId(c)
	if err != nil {
		return err
	}
	err = x.CreateGCChecked(c, gc, x.Drawable(win), 0, nil).Check()
	if err != nil {
		return err
	}
	if err = x.MapWindowChecked(c, win).Check(); err != nil {
		return err
	}
	trace("janela solicitada")
	activate := func() {
		msg := x.ClientMessageEvent{Format: 32, Window: win, Type: atom("_NET_ACTIVE_WINDOW"),
			Data: x.ClientMessageDataUnionData32New([]uint32{1, 0, 0, 0, 0})}
		x.SendEvent(c, false, screen.Root, x.EventMaskSubstructureRedirect|x.EventMaskSubstructureNotify, string(msg.Bytes()))
	}
	activate()
	a := newScreen(w, h)
	a.kindle = kindle
	// Reserve the device toolbar until the window manager reports the real size.
	a.resize(w, h-a.px(135))
	if direct {
		a.view = "pair"
	}
	books := make(chan []Book, 1)
	if !kindle {
		go func(out chan []Book) { out <- library() }(books)
	}
	firstPaint := true
	defer func() {
		if !kindle {
			a.save()
		}
		a.disconnect()
	}()
	redraw := func() error {
		a.draw()
		buf, stride := pixels(a.canvas, bpp, pad, setup.ImageByteOrder == x.ImageOrderMSBFirst)
		rows := max(1, (min(60000, int(setup.MaximumRequestLength)*4)-64)/stride)
		for y := 0; y < a.h; y += rows {
			lines := min(rows, a.h-y)
			if y == 0 && firstPaint {
				if e := x.PutImageChecked(c, x.ImageFormatZPixmap, x.Drawable(win), gc, uint16(a.w), uint16(lines), 0, 0, 0, screen.RootDepth, buf[:lines*stride]).Check(); e != nil {
					return e
				}
				continue
			}
			x.PutImage(c, x.ImageFormatZPixmap, x.Drawable(win), gc, uint16(a.w), uint16(lines), 0, int16(y), 0, screen.RootDepth, buf[y*stride:(y+lines)*stride])
		}
		c.Sync()
		if firstPaint {
			trace("primeira tela enviada")
			firstPaint = false
			refreshPanel()
			if direct {
				a.pair()
			}
		}
		return nil
	}
	events := make(chan xgb.Event, 64)
	done := make(chan struct{})
	defer close(done)
	go func() {
		defer close(events)
		for {
			ev, e := c.WaitForEvent()
			if e != nil {
				trace("X11: %v", e)
				return
			}
			if ev == nil {
				return
			}
			select {
			case events <- ev:
			case <-done:
				return
			}
		}
	}()
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	visible, dirty := false, true
	hiddenSince := time.Now()
	opening := true
	retried := false
	start := time.Now()
	hide := func() {
		if visible {
			hiddenSince = time.Now()
		}
		visible = false
		a.play(false)
		if !opening && (a.remote.active || a.view == "pair") {
			a.disconnect()
			if a.view == "pair" {
				a.cancelPair()
			}
		}
	}
	for !a.quit {
		if dirty && visible {
			if err := redraw(); err != nil {
				return err
			}
			dirty = false
		}
		select {
		case list := <-books:
			a.books = list
			books = nil
			trace("estante carregada")
			dirty = dirty || a.view == "home"
		case ev, ok := <-events:
			if !ok {
				return fmt.Errorf("conexão gráfica encerrada")
			}
			switch e := ev.(type) {
			case x.ConfigureNotifyEvent:
				if e.Window == win && int(e.Width) <= w && int(e.Height) <= h {
					top := max(0, int(e.Y))
					if e.Height == uint16(h) {
						top = max(top, a.px(135))
					}
					usable := min(int(e.Height), h-top)
					if usable >= int(e.Width) && (a.h != usable || a.w != int(e.Width)) {
						trace("área útil %dx%d", e.Width, usable)
						a.resize(int(e.Width), usable)
						dirty = true
					}
				}
			case x.ExposeEvent:
				dirty = e.Count == 0 || dirty
			case x.ClientMessageEvent:
				if len(e.Data.Data32) > 0 && x.Atom(e.Data.Data32[0]) == del {
					trace("fechamento solicitado pela janela")
					return nil
				}
			case x.DestroyNotifyEvent:
				trace("janela encerrada pelo sistema")
				return nil
			case x.UnmapNotifyEvent:
				trace("janela desativada")
				hide()
			case x.MapNotifyEvent:
				trace("janela aberta")
				visible = true
				dirty = true
			case x.VisibilityNotifyEvent:
				trace("visibilidade %d", e.State)
				if e.State == x.VisibilityFullyObscured {
					hide()
				} else {
					visible = true
				}
				dirty = true
			case x.ButtonReleaseEvent:
				if visible && e.Detail == 1 {
					opening = false
					a.touch(int(e.EventX), int(e.EventY))
					dirty = true
				}
			}
		case now := <-tick.C:
			if opening && now.Sub(start) > time.Second && !retried {
				retried = true
				if !visible {
					activate()
				} else {
					dirty = true
				}
			}
			if opening && visible && now.Sub(start) > 2*time.Second {
				opening = false
			}
			if !visible && now.Sub(hiddenSince) > 8*time.Second {
				return fmt.Errorf("janela não visível por 8 s")
			}
			if visible {
				a.poll(now)
				dirty = a.tick(now) || dirty
			}
		case res := <-a.remote.ch:
			dirty = a.receive(res) || dirty
			if kindle && a.remote.active {
				return a.startControl()
			}
		}
	}
	return nil
}
func main() {
	executable, e := os.Executable()
	if e != nil {
		return
	}
	if os.Chdir(filepath.Dir(executable)) != nil {
		return
	}
	if f, err := os.OpenFile("inicio.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600); err == nil {
		if stat, e := f.Stat(); e == nil && stat.Size() > 32768 {
			_ = f.Truncate(0)
		}
		diagnostics.SetOutput(f)
		defer f.Close()
	}
	trace("Folheia 0.5.2, leitor original=%t", len(os.Args) == 2 && (os.Args[1] == "--kindle" || os.Args[1] == "--control"))
	defer func() {
		if v := recover(); v != nil {
			trace("falha %T", v)
			for i := 2; i <= 7; i++ {
				_, file, line, ok := runtime.Caller(i)
				if !ok {
					break
				}
				trace("%s:%d", filepath.Base(file), line)
			}
		}
	}()
	initClient()
	if err := run(); err != nil {
		trace("erro: %v", err)
		fmt.Fprintln(os.Stderr, err)
	}
	trace("fim")
}
