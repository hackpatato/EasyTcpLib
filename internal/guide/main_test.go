package main

import (
	"bytes"
	"html"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestPublishedGuide(t *testing.T) {
	for lang, file := range pages {
		t.Run(lang, func(t *testing.T) {
			want, err := render("../..", lang)
			if err != nil {
				t.Fatal(err)
			}
			page, err := os.ReadFile("../../docs/" + file)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(page, want) {
				t.Fatal("refresh docs with go run -buildvcs=false ./internal/guide")
			}
			for _, marker := range []string{`<html lang="` + lang + `">`, `href="tr.html"`, `href="index.html"`, "./chat -listen", "./calculator -server", "guide.js", "stack.svg", "mark.svg", "guide.css", "examples/internal/demo/client.go"} {
				if !bytes.Contains(page, []byte(marker)) {
					t.Errorf("missing %q", marker)
				}
			}
			for _, name := range []string{"guide.js", "stack.svg", "mark.svg", "guide.css"} {
				if _, err := os.Stat("../../docs/" + name); err != nil {
					t.Error(err)
				}
			}
			for _, link := range regexp.MustCompile(`href="#([^"]+)"`).FindAllSubmatch(page, -1) {
				if bytes.Count(page, []byte(`id="`+string(link[1])+`"`)) != 1 {
					t.Errorf("missing or duplicate target %s", link[1])
				}
			}
		})
	}
}

func TestHighlightPreservesCodeAndEscapesMarkup(t *testing.T) {
	src := "package demo\n// <img src=x>\nfunc greet(){println(\"<script>&\")}\n"
	marked := string(highlight(src))
	if strings.Contains(marked, "<img") || strings.Contains(marked, "<script") || !strings.Contains(marked, `class="kw"`) {
		t.Fatal(marked)
	}
	plain := regexp.MustCompile(`<span class="[a-z]+">|</span>`).ReplaceAllString(marked, "")
	if got := html.UnescapeString(plain); got != src {
		t.Fatalf("copied %q, want %q", got, src)
	}
}
