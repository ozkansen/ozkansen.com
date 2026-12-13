package markdown

import (
	"strings"
	"testing"
)

func TestRenderImageAddsFigureAndLazyLoading(t *testing.T) {
	body, err := RenderString(`![Kamu API’si](/uploads/a.webp "Kamu paneli")`)
	if err != nil {
		t.Fatalf("RenderString: %v", err)
	}
	for _, want := range []string{
		"<figure>",
		`class="lightbox-open"`,
		`data-lightbox-caption="Kamu paneli"`,
		`src="/uploads/a.webp"`,
		`alt="Kamu API’si"`,
		`loading="lazy"`,
		`<figcaption>Kamu paneli</figcaption>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("çıktı %q içermiyor:\n%s", want, body)
		}
	}
}

func TestRenderImageRejectsUnsafeScheme(t *testing.T) {
	body, err := RenderString(`![zararlı](javascript:alert(1))`)
	if err != nil {
		t.Fatalf("RenderString: %v", err)
	}
	if strings.Contains(body, "<img") {
		t.Errorf("güvenli olmayan image src üretildi:\n%s", body)
	}
}
