package main

import (
	"encoding/json"
	"fmt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/draw"
	"os"
	"regexp"
	"strings"
	"time"
)

type Settings struct {
	Seconds, Minutes, Size int
	Positions              map[string]int
}
type Target struct {
	image.Rectangle
	act func()
}
type Reader struct {
	Settings
	w, h, x, y       int
	canvas           *image.Gray
	fonts            map[int]font.Face
	hit              []Target
	books            []Book
	shelf, page      int
	view, title, err string
	raw              string
	kindle, ready    bool
	turnKey          func(bool) bool
	pages            [][]string
	mark             string
	quit, playing    bool
	due, until, last time.Time
	remote           Remote
	pace             paceTracker
}

func New(w, h int) *Reader {
	a := newScreen(w, h)
	a.books = library()
	return a
}
func newScreen(w, h int) *Reader {
	a := &Reader{w: w, h: h, canvas: image.NewGray(image.Rect(0, 0, w, h)), fonts: map[int]font.Face{}, view: "home"}
	a.Settings = Settings{45, 30, 1, map[string]int{}}
	if b, e := os.ReadFile("leitura.json"); e == nil {
		json.Unmarshal(b, &a.Settings)
	}
	if a.Seconds < 5 || a.Seconds > 300 {
		a.Seconds = 45
	}
	if a.Minutes < 0 || a.Minutes > 60 {
		a.Minutes = 30
	}
	if a.Size < 0 || a.Size > 2 {
		a.Size = 1
	}
	if a.Positions == nil {
		a.Positions = map[string]int{}
	}
	a.remote.ch = make(chan Result, 8)
	return a
}
func (a *Reader) save() {
	if a.kindle {
		return
	}
	if a.mark != "" {
		a.Positions[a.mark] = a.page
	}
	data, _ := json.Marshal(a.Settings)
	if e := os.WriteFile("leitura.tmp", data, 0600); e != nil || os.Rename("leitura.tmp", "leitura.json") != nil {
		a.err = "Não foi possível salvar o progresso."
	}
}
func (a *Reader) px(v int) int { return (v*a.w + 536) / 1072 }
func (a *Reader) face(size int) font.Face {
	if f := a.fonts[size]; f != nil {
		return f
	}
	t := goregular.TTF
	s := size
	if s < 0 {
		s = -s
		t = gobold.TTF
	}
	ft, _ := opentype.Parse(t)
	f, _ := opentype.NewFace(ft, &opentype.FaceOptions{Size: float64(a.px(s)), DPI: 72, Hinting: font.HintingFull})
	a.fonts[size] = f
	return f
}
func measure(f font.Face, s string) int { return font.MeasureString(f, s).Ceil() }
func (a *Reader) layout(text string) [][]string {
	f := a.face(36 + a.Size*6)
	max := a.w - 2*a.px(72)
	count := (a.h - a.px(345)) / a.px(55+9*a.Size)
	if count < 3 {
		count = 3
	}
	var pages [][]string
	var lines []string
	emit := func(s string) {
		if len(lines) >= count {
			pages = append(pages, lines)
			lines = nil
		}
		lines = append(lines, s)
	}
	widths := map[rune]fixed.Int26_6{}
	width := func(c rune) fixed.Int26_6 {
		if v, ok := widths[c]; ok {
			return v
		}
		v, _ := f.GlyphAdvance(c)
		widths[c] = v
		return v
	}
	for _, p := range strings.Split(text, "\n") {
		words := strings.Fields(p)
		if len(words) == 0 {
			continue
		}
		cur := ""
		var length fixed.Int26_6
		for _, word := range words {
			if cur != "" {
				length += width(' ')
			}
			var dw fixed.Int26_6
			for _, r := range word {
				dw += width(r)
			}
			if (length+dw).Ceil() > max && cur != "" {
				emit(cur)
				cur = ""
				length = 0
			}
			if cur != "" {
				cur += " "
			}
			if dw.Ceil() > max {
				for _, r := range word {
					v := width(r)
					if (length+v).Ceil() > max && cur != "" {
						emit(cur)
						cur = ""
						length = 0
					}
					cur += string(r)
					length += v
				}
			} else {
				cur += word
				length += dw
			}
		}
		if cur != "" {
			emit(cur)
		}
	}
	if len(lines) > 0 {
		pages = append(pages, lines)
	}
	return pages
}

var fileTag = regexp.MustCompile("_[A-Za-z0-9_-]{13,}$")

func bookTitle(s string) string {
	v := strings.TrimSpace(fileTag.ReplaceAllString(s, ""))
	if v == "" {
		return s
	}
	return v
}
func (a *Reader) resize(w, h int) {
	if w < 500 || h < w || (w == a.w && h == a.h) {
		return
	}
	if a.w != w {
		for _, f := range a.fonts {
			f.Close()
		}
		a.fonts = map[int]font.Face{}
	}
	a.w, a.h = w, h
	a.canvas = image.NewGray(image.Rect(0, 0, w, h))
	if len(a.pages) > 0 && a.raw != "" {
		before := 0
		for _, p := range a.pages[:a.page] {
			for _, l := range p {
				before += len(strings.Fields(l))
			}
		}
		a.pages = a.layout(a.raw)
		a.page = 0
		for a.page+1 < len(a.pages) {
			for _, l := range a.pages[a.page] {
				before -= len(strings.Fields(l))
			}
			if before < 0 {
				break
			}
			a.page++
		}
	}
}
func (a *Reader) open(b Book) {
	text, e := readBook(b)
	if e != nil {
		a.err = e.Error()
		return
	}
	pages := a.layout(text)
	if len(pages) == 0 {
		a.err = invalid.Error()
		return
	}
	a.err = ""
	a.pages = pages
	a.title = bookTitle(b.Title)
	a.raw = text
	a.mark = b.File
	if a.mark == "" {
		a.mark = "#" + b.Title
	}
	a.page = min(len(pages)-1, max(0, a.Positions[a.mark]))
	a.view = "read"
	a.playing = false
}
func (a *Reader) exitBook() {
	a.playing = false
	a.save()
	a.page = 0
	a.remote.next = time.Time{}
	a.view = "home"
	a.pages = nil
	a.raw = ""
	a.mark = ""
}
func (a *Reader) interval() { a.due = time.Now().Add(time.Duration(a.Seconds) * time.Second) }
func (a *Reader) limit() {
	a.until = time.Time{}
	if a.Minutes > 0 {
		a.until = time.Now().Add(time.Duration(a.Minutes) * time.Minute)
	}
}
func (a *Reader) play(on bool) {
	if !on {
		a.pace = paceTracker{}
	}
	a.playing = on && a.view == "read" && a.page+1 < len(a.pages)
	if a.kindle {
		a.playing = on && a.remote.active && a.ready
	}
	if a.playing {
		a.interval()
		a.limit()
	}
}
func (a *Reader) move(n int) {
	if a.kindle {
		if !a.remote.active || !a.ready || a.turnKey == nil || !a.turnKey(n > 0) {
			a.play(false)
			a.ready = false
		}
		a.interval()
		return
	}
	a.page = min(len(a.pages)-1, max(0, a.page+n))
	if a.page == len(a.pages)-1 {
		a.playing = false
	}
	a.interval()
	a.save()
}
func (a *Reader) tick(t time.Time) bool {
	if a.playing && ((!a.last.IsZero() && (t.Unix()-a.last.Unix() > 8 || t.Before(a.last))) || (!a.until.IsZero() && !t.Before(a.until))) {
		a.play(false)
		return true
	}
	a.last = t
	if a.playing && !t.Before(a.due) {
		a.move(1)
		if a.pace.enabled {
			a.pace.since = t
		}
		return true
	}
	return false
}
func (a *Reader) rect(r image.Rectangle, g byte) {
	draw.Draw(a.canvas, r, image.NewUniform(color.Gray{g}), image.Point{}, draw.Src)
}
func (a *Reader) label(s string, x, y, w, size int, center bool, c byte) {
	f := a.face(size)
	if measure(f, s) > w {
		rs := []rune(s)
		for len(rs) > 0 && measure(f, string(rs)+"…") > w {
			rs = rs[:len(rs)-1]
		}
		s = string(rs) + "…"
	}
	if center {
		x += (w - measure(f, s)) / 2
	}
	d := font.Drawer{Dst: a.canvas, Src: image.NewUniform(color.Gray{c}), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
}
func (a *Reader) btn(s string, x, y, w, h int, black bool, fn func()) {
	r := image.Rect(x, y, x+w, y+h)
	a.rect(r, 0)
	ink := byte(255)
	if !black {
		a.rect(r.Inset(max(2, a.px(3))), 255)
		ink = 0
	}
	a.label(s, x+a.px(8), y+h/2+a.px(12), w-2*a.px(8), -34, true, ink)
	a.hit = append(a.hit, Target{r, fn})
}
func (a *Reader) touch(x, y int) {
	for i := len(a.hit) - 1; i >= 0; i-- {
		e := a.hit[i]
		if image.Pt(x, y).In(e.Rectangle) {
			e.act()
			return
		}
	}
}
func (a *Reader) draw() {
	a.hit = nil
	p := a.px
	m := p(58)
	w := a.w - 2*m
	h := a.h
	gap := p(18)
	a.rect(a.canvas.Bounds(), 255)
	label := a.label
	button := a.btn
	line := func(y int) { a.rect(image.Rect(m, y, m+w, y+p(3)), 0) }
	if a.view == "read" {
		button("‹ Estante", m, p(15), p(228), p(104), false, a.exitBook)
		label(a.title, m+p(248), p(80), w-p(496), -31, true, 0)
		button("Opções", m+w-p(228), p(15), p(228), p(104), false, func() { a.play(false); a.view = "settings" })
		line(p(139))
		for i, s := range a.pages[a.page] {
			label(s, p(72), p(213)+i*p(55+9*a.Size), a.w-2*p(72), 36+6*a.Size, false, 0)
		}
		y := h - p(168)
		a.rect(image.Rect(m, y, m+w, y+p(7)), 205)
		a.rect(image.Rect(m, y, m+(a.page+1)*w/len(a.pages), y+p(7)), 0)
		a.hit = append(a.hit, Target{image.Rect(0, p(143), a.w/3, y), func() { a.move(-1) }}, Target{image.Rect(a.w/3, p(143), 2*a.w/3, y), func() { a.play(false); a.view = "settings" }}, Target{image.Rect(2*a.w/3, p(143), a.w, y), func() { a.move(1) }})
		label(fmt.Sprintf("%d / %d", a.page+1, len(a.pages)), m, y+p(95), w/3, -34, false, 0)
		if a.remote.active {
			label("iPhone", m+w/3, y+p(94), w/5, 28, false, 0)
		}
		s := fmt.Sprintf("Iniciar · %d s", a.Seconds)
		if a.playing {
			s = "Pausar"
		}
		fn := func() { a.play(!a.playing) }
		if a.page+1 == len(a.pages) {
			s = "Voltar à estante"
			fn = a.exitBook
		}
		button(s, m+w-p(430), y+p(31), p(430), p(108), true, fn)
		return
	}
	label("Folheia", m, p(110), w-p(270), -72, false, 0)
	back := "Sair"
	fn := func() { a.quit = true }
	if a.view != "home" {
		back = "Voltar"
		fn = func() {
			if a.view == "pair" {
				a.disconnect()
				a.cancelPair()
			} else if a.mark == "" {
				a.view = "home"
			} else {
				a.view = "read"
			}
			a.save()
		}
	}
	if a.kindle {
		back = "Sair"
		fn = func() { a.quit = true }
	}
	button(back, m+w-p(228), p(39), p(228), p(94), false, fn)
	line(p(176))
	if a.view == "home" {
		label("Minha estante", m, p(277), w, -49, false, 0)
		count := fmt.Sprint(len(a.books)) + " livros disponíveis neste dispositivo"
		if a.books == nil {
			count = "Carregando livros…"
		}
		label(count, m, p(341), w, 32, false, 50)
		n := max(1, (h-p(690))/p(158))
		for j := 0; j < n && a.shelf+j < len(a.books); j++ {
			b := a.books[a.shelf+j]
			y := p(391 + j*158)
			a.rect(image.Rect(m, y, m+p(11), y+p(99)), 0)
			label(bookTitle(b.Title), m+p(41), y+p(46), w-p(115), -39, false, 0)
			sub := "Conto do Folheia"
			if b.File != "" {
				sub = "Arquivo local"
			}
			key := b.File
			if key == "" {
				key = "#" + b.Title
			}
			if v := a.Positions[key]; v > 0 {
				sub += "   ·   Página " + fmt.Sprint(v+1)
			}
			label(sub, m+p(41), y+p(97), w-p(120), 30, false, 55)
			label("›", m+w-p(73), y+p(73), p(70), -62, true, 0)
			a.hit = append(a.hit, Target{image.Rect(m, y-p(16), m+w, y+p(130)), func() { a.open(b) }})
		}
		if len(a.books) > n {
			if a.shelf > 0 {
				button("Anterior", m, h-p(290), w/2-gap, p(95), false, func() { a.shelf = max(0, a.shelf-n) })
			}
			if a.shelf+n < len(a.books) {
				button("Mais livros", m+w/2+gap, h-p(290), w/2-gap, p(95), false, func() { a.shelf += n })
			}
		}
		button("Ajustes", m, h-p(149), w/3, p(110), false, func() { a.err = ""; a.view = "settings" })
		connect := "Conectar iPhone"
		if a.remote.active {
			connect = "Desconectar iPhone"
		}
		button(connect, m+w/3+gap, h-p(149), w-w/3-gap, p(110), true, func() {
			if a.remote.active {
				a.disconnect()
			} else {
				a.pair()
			}
		})
		if a.err != "" {
			label(a.err, m, h-p(164), w, -29, true, 0)
		}
		return
	}
	if a.view == "pair" {
		a.drawPair()
		return
	}
	row := func(title string, y int, values []int, selected int, render func(int) string, action func(int)) {
		label(title, m, p(y), w, -40, false, 0)
		bw := (w - (len(values)-1)*gap) / len(values)
		for i, v := range values {
			button(render(v), m+i*(bw+gap), p(y+44), bw, p(111), v == selected, func() { action(v) })
		}
	}
	num := func(n int) string {
		if n == 0 {
			return "Livre"
		}
		return fmt.Sprint(n)
	}
	row("Segundos por página", 270, []int{5, 15, 30, 45, 60, 90}, a.Seconds, num, func(v int) { a.Seconds = v })
	row("Parar após quantos minutos?", 506, []int{10, 15, 30, 45, 60, 0}, a.Minutes, num, func(v int) { a.Minutes = v })
	if a.mark == "" {
		row("Tamanho do texto", 747, []int{0, 1, 2}, a.Size, func(v int) string { return []string{"Pequeno", "Médio", "Grande"}[v] }, func(v int) {
			if a.Size != v {
				a.Size = v
				a.Positions = map[string]int{}
			}
		})
		label("Mudar o tamanho reinicia a paginação dos livros.", m, p(971), w, 30, false, 0)
	} else {
		s := "Conectar iPhone"
		if a.remote.active {
			s = "Desconectar iPhone"
		}
		button(s, m, p(760), w, p(119), true, func() {
			if a.remote.active {
				a.disconnect()
			} else {
				a.pair()
			}
		})
		label("O controle usa internet. O temporizador funciona offline.", m, p(933), w, 30, false, 0)
		button("Voltar à estante", m, h-p(160), w, p(109), false, a.exitBook)
	}
	if a.err != "" {
		label(a.err, m, h-p(212), w, -30, false, 0)
	}
}
