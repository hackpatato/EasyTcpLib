// Command guide renders both static manuals from the repository root.
package main

import (
	"bytes"
	"html/template"
	"log"
	"os"
	"path/filepath"
)

var pages = map[string]string{"en": "index.html", "tr": "tr.html"}

func render(root, lang string) ([]byte, error) {
	translate := func(en, tr string) string {
		if lang == "tr" {
			return tr
		}
		return en
	}
	t, err := template.New("index.html").Funcs(template.FuncMap{"t": translate, "highlight": highlight}).ParseFiles(filepath.Join(root, "internal/guide/index.html"))
	if err != nil {
		return nil, err
	}
	data := map[string]string{"lang": lang}
	for _, name := range []string{"server", "client", "messages", "chat", "calculator", "demo"} {
		file := name + "/main.go"
		if name == "demo" {
			file = "internal/demo/client.go"
		}
		src, err := os.ReadFile(filepath.Join(root, "examples", file))
		if err != nil {
			return nil, err
		}
		data[name] = string(src)
	}
	var out bytes.Buffer
	err = t.Execute(&out, data)
	return out.Bytes(), err
}

func main() {
	for lang, file := range pages {
		out, err := render(".", lang)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join("docs", file), out, 0644); err != nil {
			log.Fatal(err)
		}
	}
}
