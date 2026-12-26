package main

import (
	"bytes"
	"os"
	"regexp"
	"testing"
)

func TestPublishedGuide(t *testing.T) {
	want, err := render("../..")
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("../../docs/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(page, want) {
		t.Fatal("refresh docs/index.html with go run ./internal/guide")
	}
	for _, link := range regexp.MustCompile(`href="#([^"]+)"`).FindAllSubmatch(page, -1) {
		if bytes.Count(page, []byte(`id="`+string(link[1])+`"`)) != 1 {
			t.Errorf("missing or duplicate target %s", link[1])
		}
	}
}
