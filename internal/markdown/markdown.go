package markdown

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(&imageRenderer{}, 500))),
)

// Render, güvenli (ham HTML kapalı) GFM Markdown'ı templ bileşenine çevirir.
func Render(source string) templ.Component {
	body, err := RenderString(source)
	if err != nil {
		return templ.Raw("")
	}
	return templ.Raw(body)
}

// RenderString, Markdown çıktısını test edilebilir bir string olarak döndürür.
func RenderString(source string) (string, error) {
	var buf bytes.Buffer
	if err := md.Convert([]byte(source), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

type imageRenderer struct{}

func (r *imageRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindImage, r.renderImage)
}

func (r *imageRenderer) renderImage(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	image, ok := node.(*ast.Image)
	if !ok {
		return ast.WalkContinue, nil
	}

	alt := imageAlt(image, source)
	dest := string(image.Destination)
	title := string(image.Title)
	if !safeImageURL(dest) {
		_, _ = w.WriteString(html.EscapeString(alt))
		return ast.WalkSkipChildren, nil
	}

	if title != "" {
		_, _ = w.WriteString("<figure>")
	}
	_, _ = fmt.Fprintf(w, `<a class="lightbox-open" href="%s" data-lightbox-src="%s" data-lightbox-alt="%s" data-lightbox-caption="%s"><img src="%s" alt="%s" loading="lazy" decoding="async"></a>`,
		html.EscapeString(dest), html.EscapeString(dest), html.EscapeString(alt), html.EscapeString(title),
		html.EscapeString(dest), html.EscapeString(alt))
	if title != "" {
		_, _ = fmt.Fprintf(w, `<figcaption>%s</figcaption></figure>`, html.EscapeString(title))
	}
	return ast.WalkSkipChildren, nil
}

func imageAlt(image *ast.Image, source []byte) string {
	var builder strings.Builder
	for child := image.FirstChild(); child != nil; child = child.NextSibling() {
		if text, ok := child.(*ast.Text); ok {
			builder.Write(text.Segment.Value(source))
		}
	}
	return builder.String()
}

func safeImageURL(raw string) bool {
	if raw == "" {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch parsed.Scheme {
	case "", "http", "https":
		return true
	default:
		return false
	}
}
