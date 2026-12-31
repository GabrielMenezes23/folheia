package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"
)

type Result struct {
	ID, Key, Pin, Confirm, Error string
	Connected                    bool
	Listening                    bool
	Cmd                          *struct {
		Seq, Value int
		Action     string
	}
	cycle     int
	op        string
	published *readerState
}
type readerState struct {
	Seq, Interval, Limit, Pace int
	Playing, Selecting         bool
}
type Remote struct {
	id, key, pin, confirm string
	cycle, seq, fail      int
	active, busy          bool
	next                  time.Time
	ch                    chan Result
	published             *readerState
	refresh               time.Time
}

var client *http.Client

func send(o map[string]any) (out Result) {
	out.Error = "offline"
	if client == nil {
		return
	}
	b, _ := json.Marshal(o)
	resp, err := client.Post("https://folheia-eight.vercel.app/api/sync", "application/json", bytes.NewReader(b))
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return
	}
	var r Result
	if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&r) != nil {
		return
	}
	return r
}
func initClient() {
	b, err := os.ReadFile("cacert.pem")
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(b) {
		return
	}
	client = &http.Client{Timeout: 7 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func (a *Reader) request(op string) {
	r := &a.remote
	if r.busy {
		return
	}
	r.busy = true
	o := map[string]any{"op": op, "id": r.id, "key": r.key}
	if op == "approve" {
		o["confirm"] = r.confirm
	}
	var publication *readerState
	if r.active || op == "approve" {
		o["state"] = map[string]any{"book": 2, "seq": r.seq, "page": a.page, "interval": a.Seconds, "limit": a.Minutes, "playing": a.playing}
		if a.kindle {
			o["state"].(map[string]any)["kindle"] = true
			o["state"].(map[string]any)["pace"] = a.paceState()
			o["state"].(map[string]any)["selecting"] = !a.ready
			if r.active && op == "poll" {
				if a.ready {
					o["listen"] = true
					o["after"] = r.seq
				}
				current := readerState{r.seq, a.Seconds, a.Minutes, a.paceState(), a.playing, !a.ready}
				if r.published != nil && *r.published == current && time.Now().Before(r.refresh) {
					delete(o, "state")
				} else {
					publication = &current
				}
			}
		} else if a.mark == "" {
			o["state"].(map[string]any)["selecting"] = true
		}
	}
	ch, cycle := r.ch, r.cycle
	go func() { x := send(o); x.cycle = cycle; x.op = op; x.published = publication; ch <- x }()
}
func (a *Reader) disconnect() {
	r := &a.remote
	if r.id != "" {
		o := map[string]any{"op": "close", "id": r.id, "key": r.key}
		go send(o)
	}
	*r = Remote{ch: r.ch, cycle: r.cycle + 1}
}
func (a *Reader) pair() { a.disconnect(); a.err = ""; a.view = "pair"; a.request("create") }
func (a *Reader) cancelPair() {
	if a.kindle {
		a.quit = true
		return
	}
	a.view = "settings"
	if a.mark == "" {
		a.view = "home"
	}
}
func (a *Reader) drawPair() {
	r := &a.remote
	p := a.px
	m := p(55)
	w := a.w - 2*m
	title := "Abra no iPhone"
	if a.kindle {
		title = "Leitor da Amazon · 0.5.2"
	}
	a.label(title, m, p(305), w, -43, true, 0)
	a.label("folheia-eight.vercel.app/i", m, p(418), w, 42, true, 0)
	s, desc := r.pin, "PIN válido por 2 minutos."
	if s == "" {
		s = "Aguarde"
		desc = "Conectando ao serviço do Folheia."
	}
	if r.confirm != "" {
		s = r.confirm
		desc = "Autorize apenas se os números coincidirem."
	}
	a.label(s, m, p(660), w, -142, true, 0)
	a.label(desc, m, p(778), w, 36, true, 0)
	if r.confirm != "" {
		a.btn("Autorizar iPhone", m, p(869), w, p(130), true, func() { a.request("approve") })
	}
	if a.kindle {
		a.label("Depois de autorizar, abra um livro na biblioteca.", m, p(1060), w, 34, true, 0)
		a.label("Só as páginas serão controladas, por até uma hora.", m, p(1120), w, 32, true, 0)
		a.label("Para encerrar, toque em Desconectar no iPhone.", m, p(1180), w, 32, true, 0)
	} else {
		a.label("O conteúdo dos livros fica no Kindle.", m, p(1090), w, 31, true, 0)
	}
}
func (a *Reader) poll(t time.Time) {
	r := &a.remote
	if r.id != "" && !r.busy && t.After(r.next) && (r.active || r.confirm == "") {
		a.request("poll")
	}
}
func (a *Reader) receive(x Result) bool {
	r := &a.remote
	if r.cycle != x.cycle {
		return false
	}
	if x.op == "create" || x.op == "approve" || (x.op == "poll" && r.fail == 0 && x.Error != "") {
		trace("rede %s sucesso=%t", x.op, x.Error == "")
	}
	r.busy = false
	r.next = time.Now().Add(1350 * time.Millisecond)
	if x.Error != "" {
		if a.kindle {
			a.play(false)
		}
		r.fail++
		if x.Error == "offline" && r.fail < 3 && x.op == "poll" {
			return false
		}
		a.disconnect()
		if a.view == "pair" {
			a.cancelPair()
		}
		a.err = "Conexão encerrada. Verifique a internet e tente de novo."
		return true
	}
	r.fail = 0
	if x.published != nil {
		r.published = x.published
		r.refresh = time.Now().Add(9 * time.Second)
	}
	switch x.op {
	case "create":
		r.id = x.ID
		r.key = x.Key
		r.pin = x.Pin
		return true
	case "approve":
		if x.Connected {
			r.active = true
			a.save()
			a.view = "read"
			if a.mark == "" && !a.kindle {
				a.view = "home"
			}
			return true
		}
	case "poll":
		if !r.active {
			r.confirm = x.Confirm
			return x.Confirm != ""
		}
		if a.kindle && a.ready {
			if x.Listening {
				r.next = time.Time{}
			} else {
				r.next = time.Now().Add(350 * time.Millisecond)
			}
		}
		c := x.Cmd
		if c == nil || c.Seq != r.seq+1 {
			return false
		}
		r.seq = c.Seq
		if a.kindle {
			r.next = time.Time{}
		}
		if a.view != "read" || (a.kindle && !a.ready) {
			return false
		}
		switch c.Action {
		case "adapt":
			if a.kindle {
				a.setPace(c.Value == 1, time.Now())
			}
		case "next":
			a.manualTurn(true, time.Now())
		case "prev":
			a.manualTurn(false, time.Now())
		case "play":
			if a.pace.enabled {
				return false
			}
			a.play(true)
		case "pause":
			a.play(false)
		case "interval":
			if c.Value >= 5 && c.Value <= 300 {
				a.pace = paceTracker{}
				a.Seconds = c.Value
				a.interval()
				a.save()
			}
		case "limit":
			switch c.Value {
			case 0, 1, 10, 15, 30, 45, 60:
				a.Minutes = c.Value
				a.limit()
				a.save()
			}
		}
		return true
	}
	return false
}
