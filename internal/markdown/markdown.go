package markdown

import (
	"bytes"

	"github.com/a-h/templ"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

var renderer = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

// Render, güvenli (ham HTML kapalı) GFM Markdown'ı templ bileşenine çevirir.
func Render(source string) templ.Component {
	var buf bytes.Buffer
	if err := renderer.Convert([]byte(source), &buf); err != nil {
		return templ.Raw("")
	}
	return templ.Raw(buf.String())
}
