package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"golang.org/x/net/html"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

//go:embed contos.json
var samples []byte

type Book struct {
	Title, File string
	Pages       []string
	Palm        bool
}

func library() []Book {
	var b []Book
	files, _ := os.ReadDir("livros")
	for _, f := range files {
		ext := strings.ToLower(filepath.Ext(f.Name()))
		if f.Type().IsRegular() && (ext == ".txt" || ext == ".epub") {
			b = append(b, Book{Title: strings.TrimSuffix(f.Name(), filepath.Ext(f.Name())), File: f.Name()})
		}
	}
	b = append(b, findPalm("/mnt/us/documents")...)
	var local []Book
	json.Unmarshal(samples, &local)
	return append(b, local...)
}

var invalid = errors.New("Use um EPUB de texto sem proteção ou TXT em UTF-8.")
var large = errors.New("Livro grande demais para esta versão.")

func readBook(b Book) (string, error) {
	if b.Palm {
		return readPalm(b.File)
	}
	if b.File == "" {
		return strings.ReplaceAll(strings.Join(b.Pages, "\n\n"), "|", "\n"), nil
	}
	name := filepath.Join("livros", filepath.Base(b.File))
	info, err := os.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return "", invalid
	}
	if info.Size() > 64<<20 {
		return "", large
	}
	if strings.ToLower(filepath.Ext(name)) == ".txt" {
		if info.Size() > 3<<20 {
			return "", large
		}
		data, err := os.ReadFile(name)
		if err != nil || !utf8.Valid(data) {
			return "", invalid
		}
		return strings.TrimPrefix(string(data), "\ufeff"), nil
	}
	return epub(name)
}
func epub(name string) (string, error) {
	z, e := zip.OpenReader(name)
	if e != nil {
		return "", invalid
	}
	defer z.Close()
	if len(z.File) > 10000 {
		return "", large
	}
	items := map[string]*zip.File{}
	for _, v := range z.File {
		items[path.Clean(v.Name)] = v
	}
	if items["META-INF/rights.xml"] != nil || items["META-INF/encryption.xml"] != nil {
		return "", invalid
	}
	budget := int64(16 << 20)
	get := func(s string) ([]byte, error) {
		x := items[s]
		if x == nil || x.Flags&1 != 0 {
			return nil, invalid
		}
		if x.UncompressedSize64 > 4<<20 || x.UncompressedSize64 > uint64(budget) {
			return nil, large
		}
		r, e := x.Open()
		if e != nil {
			return nil, invalid
		}
		defer r.Close()
		data, e := io.ReadAll(io.LimitReader(r, int64(x.UncompressedSize64)+1))
		if e != nil || uint64(len(data)) != x.UncompressedSize64 {
			return nil, invalid
		}
		budget -= int64(len(data))
		return data, nil
	}
	data, e := get("META-INF/container.xml")
	if e != nil {
		return "", e
	}
	var container struct {
		Files []struct {
			Path string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if xml.Unmarshal(data, &container) != nil || len(container.Files) == 0 {
		return "", invalid
	}
	opf := path.Clean(container.Files[0].Path)
	data, e = get(opf)
	if e != nil {
		return "", e
	}
	var pkg struct {
		Items []struct {
			ID   string `xml:"id,attr"`
			Href string `xml:"href,attr"`
		} `xml:"manifest>item"`
		Spine []struct {
			ID string `xml:"idref,attr"`
		} `xml:"spine>itemref"`
	}
	if xml.Unmarshal(data, &pkg) != nil || len(pkg.Spine) > 1600 {
		return "", invalid
	}
	m := map[string]string{}
	for _, x := range pkg.Items {
		u, e := url.Parse(x.Href)
		if e != nil || u.IsAbs() || u.Host != "" {
			continue
		}
		m[x.ID] = path.Join(path.Dir(opf), u.Path)
	}
	var out strings.Builder
	for _, x := range pkg.Spine {
		data, e = get(m[x.ID])
		if e != nil {
			return "", e
		}
		scan := html.NewTokenizer(bytes.NewReader(data))
		skip := false
		for {
			kind := scan.Next()
			if kind == html.ErrorToken {
				break
			}
			if kind == html.TextToken {
				if !skip {
					out.Write(scan.Text())
				}
			} else if kind != html.CommentToken {
				t, _ := scan.TagName()
				switch string(t) {
				case "head", "style", "script", "svg":
					skip = kind == html.StartTagToken
				case "p", "div", "br", "li", "h1", "h2", "h3", "h4", "blockquote", "section":
					if !skip {
						out.WriteByte('\n')
					}
				}
			}
		}
		out.WriteByte('\n')
		if out.Len() > 3<<20 {
			return "", large
		}
	}
	if strings.TrimSpace(out.String()) == "" {
		return "", invalid
	}
	return out.String(), nil
}
