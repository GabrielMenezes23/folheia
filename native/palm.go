package main

import (
	"bytes"
	"encoding/binary"
	"golang.org/x/net/html"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var be = binary.BigEndian

type palmDoc struct {
	offsets     []int64
	flags       uint16
	compression uint16
	size        int
}

func header(f *os.File) (palmDoc, error) {
	var doc palmDoc
	st, e := f.Stat()
	if e != nil || st.Size() > 256<<20 {
		return doc, invalid
	}
	h := make([]byte, 86)
	if _, e = f.ReadAt(h, 0); e != nil || string(h[60:68]) != "BOOKMOBI" {
		return doc, invalid
	}
	records := int(be.Uint16(h[76:]))
	start := int64(be.Uint32(h[78:]))
	if records < 2 || start < int64(78+records*8) {
		return doc, invalid
	}
	rec := make([]byte, 244)
	if _, e = f.ReadAt(rec, start); e != nil || be.Uint16(rec[12:]) != 0 || string(rec[16:20]) != "MOBI" {
		return doc, invalid
	}
	if be.Uint32(rec[28:]) != 65001 {
		return doc, invalid
	}
	version := be.Uint32(rec[36:])
	if version != 6 && version != 8 {
		return doc, invalid
	}
	doc.compression = be.Uint16(rec)
	if doc.compression != 1 && doc.compression != 2 {
		return doc, invalid
	}
	doc.size = int(be.Uint32(rec[4:]))
	n := int(be.Uint16(rec[8:]))
	if n == 0 || n >= records || n > 2048 || doc.size <= 0 || doc.size > 4<<20 {
		return doc, large
	}
	if be.Uint32(rec[20:]) >= 228 {
		doc.flags = be.Uint16(rec[242:])
	}
	table := make([]byte, records*8)
	if _, e = f.ReadAt(table, 78); e != nil {
		return doc, invalid
	}
	for i := 1; i <= n+1; i++ {
		off := st.Size()
		if i < records {
			off = int64(be.Uint32(table[i*8:]))
		}
		if off <= start || off > st.Size() {
			return doc, invalid
		}
		doc.offsets = append(doc.offsets, off)
		start = off
	}
	return doc, nil
}
func unpack(data []byte, kind, flags uint16) ([]byte, error) {
	for v := flags >> 1; v != 0; v >>= 1 {
		if v&1 == 0 {
			continue
		}
		size := 0
		for k := 0; k < 4 && k < len(data); k++ {
			ch := data[len(data)-k-1]
			size |= int(ch&127) << (7 * k)
			if ch >= 128 {
				break
			}
		}
		if size < 1 || size > len(data) {
			return nil, invalid
		}
		data = data[:len(data)-size]
	}
	if flags&1 != 0 {
		if len(data) == 0 {
			return nil, invalid
		}
		n := int(data[len(data)-1]&3) + 1
		if n > len(data) {
			return nil, invalid
		}
		data = data[:len(data)-n]
	}
	if kind == 1 {
		return data, nil
	}
	b := make([]byte, 0, 4096)
	for i := 0; i < len(data); {
		if len(b) > 16384 {
			return nil, large
		}
		c := data[i]
		i++
		switch {
		case c >= 192:
			b = append(b, ' ', c^128)
		case c >= 128:
			if i >= len(data) {
				return nil, invalid
			}
			v := int(c&63)<<8 | int(data[i])
			i++
			dist := v >> 3
			count := 3 + (v & 7)
			if dist < 1 || dist > len(b) {
				return nil, invalid
			}
			for j := 0; j < count; j++ {
				b = append(b, b[len(b)-dist])
			}
		case c == 0 || c >= 9:
			b = append(b, c)
		default:
			n := int(c)
			if i+n > len(data) {
				return nil, invalid
			}
			b = append(b, data[i:i+n]...)
			i += n
		}
	}
	return b, nil
}
func readPalm(file string) (string, error) {
	f, e := os.Open(file)
	if e != nil {
		return "", invalid
	}
	defer f.Close()
	doc, e := header(f)
	if e != nil {
		return "", e
	}
	text := make([]byte, 0, doc.size)
	for i, pos := range doc.offsets[1:] {
		n := pos - doc.offsets[i]
		if n > 65536 {
			return "", large
		}
		data := make([]byte, int(n))
		if _, e = f.ReadAt(data, doc.offsets[i]); e != nil {
			return "", invalid
		}
		block, e := unpack(data, doc.compression, doc.flags)
		if e != nil {
			return "", e
		}
		text = append(text, block...)
		if len(text) > doc.size+16384 {
			return "", invalid
		}
	}
	if len(text) < doc.size {
		return "", invalid
	}
	scanner := html.NewTokenizer(bytes.NewReader(text[:doc.size]))
	var out strings.Builder
	skip := false
	for {
		t := scanner.Next()
		if t == html.ErrorToken {
			if scanner.Err() != io.EOF {
				return "", invalid
			}
			break
		}
		if t == html.TextToken {
			if !skip {
				out.Write(bytes.Map(func(c rune) rune {
					if c == '\n' || c == '\r' || c == '\t' {
						return ' '
					}
					return c
				}, scanner.Text()))
			}
			continue
		}
		if t != html.StartTagToken && t != html.EndTagToken && t != html.SelfClosingTagToken {
			continue
		}
		tag, _ := scanner.TagName()
		switch string(tag) {
		case "head", "script", "style", "svg":
			skip = t == html.StartTagToken
		case "div", "p", "h1", "h2", "h3", "h4", "li", "br", "hr", "mbp:pagebreak":
			out.WriteByte('\n')
		}
	}
	if out.Len() < 10 {
		return "", invalid
	}
	return out.String(), nil
}
func findPalm(root string) []Book {
	var b []Book
	filepath.WalkDir(root, func(full string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.HasSuffix(d.Name(), ".sdr") || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		// Exclude Kindle setup and font calibration documents from the shelf.
		base := strings.ToLower(d.Name())
		if strings.HasSuffix(base, "-jb.azw3") || base == "fontcal.azw3" || base == "jailbroken.azw3" {
			return nil
		}
		switch strings.ToLower(filepath.Ext(full)) {
		case ".azw", ".azw3", ".mobi":
			f, e := os.Open(full)
			if e != nil {
				return nil
			}
			_, e = header(f)
			f.Close()
			if e == nil {
				b = append(b, Book{Title: strings.TrimSuffix(d.Name(), filepath.Ext(full)), File: full, Palm: true})
			}
		}
		return nil
	})
	return b
}
