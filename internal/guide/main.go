// Command guide renders the static manual from the repository root.
package main

import (
	"bytes"
	"html/template"
	"log"
	"os"
)

func render(root string) ([]byte, error) {
	t, err := template.ParseFiles(root + "/internal/guide/index.html")
	if err != nil {
		return nil, err
	}
	files := make(map[string]string)
	for _, name := range []string{"server", "client", "messages"} {
		src, err := os.ReadFile(root + "/examples/" + name + "/main.go")
		if err != nil {
			return nil, err
		}
		files[name] = string(src)
	}
	var out bytes.Buffer
	err = t.Execute(&out, files)
	return out.Bytes(), err
}

func main() {
	out, err := render(".")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("docs/index.html", out, 0644); err != nil {
		log.Fatal(err)
	}
}
