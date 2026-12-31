package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"regexp"
	"time"

	"github.com/jezek/xgb"
	x "github.com/jezek/xgb/xproto"
)

// The document launcher waits for the foreground program to exit. Give the
// approved session to a short-lived process with its own X connection.
// Only the two private pipes are shared, never the launcher's output streams.
type handoff struct {
	ID, Key          string
	Seconds, Minutes int
}

var sessionToken = regexp.MustCompile("^[a-f0-9]{48}$")
var prepareControl = func(cmd *exec.Cmd) {}

func readControl(r io.Reader) (*Reader, error) {
	var s handoff
	if json.NewDecoder(io.LimitReader(r, 512)).Decode(&s) != nil ||
		!sessionToken.MatchString(s.ID) || !sessionToken.MatchString(s.Key) ||
		s.Seconds < 5 || s.Seconds > 300 || s.Minutes < 0 || s.Minutes > 60 {
		return nil, errors.New("sessão inválida")
	}
	return &Reader{kindle: true, view: "read", Settings: Settings{Seconds: s.Seconds, Minutes: s.Minutes},
		remote: Remote{id: s.ID, key: s.Key, active: true, ch: make(chan Result, 8)}}, nil
}

func (a *Reader) startControl() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return a.transfer(exec.Command(exe, "--control"), 3*time.Second)
}

func (a *Reader) transfer(cmd *exec.Cmd, timeout time.Duration) error {
	r := &a.remote
	if !a.kindle || !r.active || r.busy || r.seq != 0 || !sessionToken.MatchString(r.id) || !sessionToken.MatchString(r.key) {
		return errors.New("controle sem autorização")
	}
	in, write, err := os.Pipe()
	if err != nil {
		return err
	}
	defer in.Close()
	defer write.Close()
	read, out, err := os.Pipe()
	if err != nil {
		return err
	}
	defer read.Close()
	defer out.Close()
	cmd.Stdin, cmd.Stdout = in, out
	prepareControl(cmd)
	if err = cmd.Start(); err != nil {
		return err
	}
	in.Close()
	out.Close()
	err = json.NewEncoder(write).Encode(handoff{r.id, r.key, a.Seconds, a.Minutes})
	write.Close()
	if err == nil {
		ready := make(chan bool, 1)
		go func() {
			var b [1]byte
			_, err := io.ReadFull(read, b[:])
			ready <- err == nil && b[0] == 1
		}()
		select {
		case ok := <-ready:
			if ok {
				*r = Remote{ch: r.ch, cycle: r.cycle + 1}
				trace("sessão transferida ao controle temporário")
				_ = cmd.Process.Release()
				return nil
			}
		case <-time.After(timeout):
		}
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	return errors.New("controle temporário indisponível")
}

func controlSession(c *xgb.Conn, in io.Reader, out io.Writer) error {
	a, err := readControl(in)
	if err != nil {
		return err
	}
	screen := x.Setup(c).DefaultScreen(c)
	if screen == nil {
		return errors.New("tela indisponível")
	}
	if _, err = out.Write([]byte{1}); err != nil {
		return err
	}
	defer func() {
		if a.remote.id != "" {
			send(map[string]any{"op": "close", "id": a.remote.id, "key": a.remote.key})
		}
	}()
	// Let the scriptlet finish and the Kindle redraw before checking focus.
	time.Sleep(850 * time.Millisecond)
	restoreDisplay()
	return a.followKindle(c, screen)
}
