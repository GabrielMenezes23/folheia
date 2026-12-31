package main

import (
	"bytes"
	"github.com/jezek/xgb"
	x "github.com/jezek/xgb/xproto"
	"io"
	"net"
	"testing"
	"time"
)

// Single fake X display, with the keyboard focus moving from the library
// to the store, then a reader and finally a dialog. No real input is sent.
func TestOnlyReaderGetsPageKeys(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("XAUTHORITY", "does-not-exist")
	app, d := net.Pipe()
	defer app.Close()
	d.SetDeadline(time.Now().Add(6 * time.Second))
	done := make(chan []byte, 1)
	go func() {
		defer d.Close()
		var sent []byte
		defer func() { done <- sent }()
		req := make([]byte, 12)
		if _, e := io.ReadFull(d, req); e != nil {
			return
		}
		s := x.SetupInfo{Status: 1, ProtocolMajorVersion: 11, ResourceIdBase: 0x100000, ResourceIdMask: 0xfffff, MaximumRequestLength: 65535, MinKeycode: 112, MaxKeycode: 113}
		data := s.Bytes()
		xgb.Put16(data[6:], uint16((len(data)-8)/4))
		d.Write(data)
		focus := uint32(5)
		for seq := uint16(1); ; seq++ {
			h := make([]byte, 4)
			if _, e := io.ReadFull(d, h); e != nil {
				return
			}
			n := int(xgb.Get16(h[2:]))*4 - 4
			if n < 0 {
				return
			}
			b := make([]byte, n)
			if _, e := io.ReadFull(d, b); e != nil {
				return
			}
			r := make([]byte, 32)
			r[0] = 1
			xgb.Put16(r[2:], seq)
			switch h[0] {
			case 101:
				r[1] = 1
				r = append(r, 0x55, 0xff, 0, 0, 0x56, 0xff, 0, 0)
			case 43:
				xgb.Put32(r[8:], focus)
			case 20:
				val := "L:A_N:application_ID:com.lab126.home"
				switch focus {
				case 6:
					val = "L:A_N:application_ID:com.lab126.store"
				case 7, 8:
					val = "L:A_N:application_ID:com.lab126.krpp"
				case 9:
					val = "L:D_N:dialog_ID:com.lab126.krpp"
				}
				r[1] = 8
				xgb.Put32(r[8:], 31)
				xgb.Put32(r[16:], uint32(len(val)))
				r = append(r, []byte(val)...)
				for len(r)%4 != 0 {
					r = append(r, 0)
				}
				focus++
			case 25:
				sent = append(sent, byte(xgb.Get32(b)), b[8], b[9])
				continue
			default:
				continue
			}
			xgb.Put32(r[4:], uint32((len(r)-32)/4))
			if _, e := d.Write(r); e != nil {
				return
			}
		}
	}()
	c, e := xgb.NewConnNet(app)
	if e != nil {
		t.Fatal(e)
	}
	k := &KindleWindow{c: c, root: 1}
	k.lookup()
	if k.turn(true) || k.turn(false) || !k.turn(true) || !k.turn(false) || k.turn(true) {
		t.Fatal("targeting")
	}
	c.Close()
	app.Close()
	if got := <-done; !bytes.Equal(got, []byte{7, 2, 113, 7, 3, 113, 8, 2, 112, 8, 3, 112}) {
		t.Fatal("unexpected key traffic", got)
	}
}
