package main

import (
	"github.com/jezek/xgb"
	x "github.com/jezek/xgb/xproto"
	"io"
	"net"
	"testing"
	"time"
)

// Fake local X display. Deliver MapNotify only after the client asks for
// mapping. End the test once the complete display has been painted.
func TestDisplayStartup(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("XAUTHORITY", "does-not-exist")
	app, display := net.Pipe()
	defer app.Close()
	display.SetDeadline(time.Now().Add(6 * time.Second))
	finished := make(chan int, 1)
	go func() {
		defer display.Close()
		rows := 0
		defer func() { finished <- rows }()
		req := make([]byte, 12)
		if _, err := io.ReadFull(display, req); err != nil {
			return
		}
		s := x.SetupInfo{Status: 1, ProtocolMajorVersion: 11, ResourceIdBase: 0x100000, ResourceIdMask: 0xfffff,
			RootsLen: 1, PixmapFormatsLen: 1, MaximumRequestLength: 65535,
			PixmapFormats: []x.Format{{Depth: 24, BitsPerPixel: 32, ScanlinePad: 32}},
			Roots:         []x.ScreenInfo{{Root: 1, RootDepth: 24, RootVisual: 4, WhitePixel: 0xffffff, WidthInPixels: 1072, HeightInPixels: 1448}}}
		data := s.Bytes()
		xgb.Put16(data[6:], uint16((len(data)-8)/4))
		if _, err := display.Write(data); err != nil {
			return
		}
		var win x.Window
		closed := false
		for seq := uint16(1); ; seq++ {
			h := make([]byte, 4)
			if _, err := io.ReadFull(display, h); err != nil {
				return
			}
			size := int(xgb.Get16(h[2:])) * 4
			if size < 4 || size > 60000 {
				return
			}
			b := make([]byte, size-4)
			if _, err := io.ReadFull(display, b); err != nil {
				return
			}
			switch h[0] {
			case 1:
				win = x.Window(xgb.Get32(b))
			case 8:
				conf := x.ConfigureNotifyEvent{Event: win, Window: win, Sequence: seq, Width: 1072, Height: 1328, Y: 120}
				display.Write(conf.Bytes())
				ev := x.MapNotifyEvent{Event: win, Window: win, Sequence: seq}
				display.Write(ev.Bytes())
			case 16, 43:
				reply := make([]byte, 32)
				reply[0] = 1
				xgb.Put16(reply[2:], seq)
				xgb.Put32(reply[8:], uint32(100+seq))
				display.Write(reply)
				if rows >= 1328 && !closed {
					closed = true
					ev := x.DestroyNotifyEvent{Event: win, Window: win, Sequence: seq}
					display.Write(ev.Bytes())
				}
			case 72:
				height := int(xgb.Get16(b[10:]))
				if len(b) != 20+1072*4*height {
					return
				}
				rows += height
			}
		}
	}()
	c, err := xgb.NewConnNet(app)
	if err != nil {
		t.Fatal(err)
	}
	err = window(c, true)
	c.Close()
	app.Close()
	if err != nil {
		t.Fatal(err)
	}
	if rows := <-finished; rows < 1328 {
		t.Fatal("incomplete frame", rows)
	}
}
