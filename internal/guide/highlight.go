package main

import (
	"go/scanner"
	"go/token"
	"html"
	"html/template"
	"strings"
)

// highlight preserves all whitespace so copying an example yields its source.
func highlight(src string) template.HTML {
	file := token.NewFileSet().AddFile("example.go", -1, len(src))
	var lexer scanner.Scanner
	lexer.Init(file, []byte(src), nil, scanner.ScanComments)
	var out strings.Builder
	last := 0
	for {
		pos, tok, lit := lexer.Scan()
		if tok == token.EOF {
			break
		}
		start := file.Offset(pos)
		var class string
		switch {
		case tok.IsKeyword():
			class = "kw"
		case tok == token.COMMENT:
			class = "comment"
		case tok == token.STRING || tok == token.CHAR:
			class = "str"
		case tok == token.INT || tok == token.FLOAT || tok == token.IMAG:
			class = "num"
		case tok == token.IDENT && strings.HasPrefix(src[start+len(lit):], "("):
			class = "fn"
		default:
			continue
		}
		end := start + len(lit)
		// The scanner may remove carriage returns from comments and raw strings.
		if start < last || !strings.HasPrefix(src[start:], lit) {
			continue
		}
		out.WriteString(html.EscapeString(src[last:start]))
		out.WriteString(`<span class="` + class + `">`)
		out.WriteString(html.EscapeString(lit))
		out.WriteString("</span>")
		last = end
	}
	out.WriteString(html.EscapeString(src[last:]))
	// Only fixed span markup is unescaped. All source bytes went through EscapeString.
	return template.HTML(out.String())
}
