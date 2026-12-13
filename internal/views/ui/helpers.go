package ui

import (
	"strconv"

	"github.com/a-h/templ"
)

// safeHref, templ'in URL doğrulamasını .templ dosyasına import eklemeden
// kullanmayı sağlar. Şema kontrolü templ.URL içinde yapılır.
func safeHref(value string) templ.SafeURL {
	return templ.URL(value)
}

// copyEmailExpr, Alpine'ın @click ifadesine gömülecek kopyalama kodunu üretir.
// E-posta adresi Go string olarak quote'lanır; böylece tırnak/özel karakter
// içeren adreslerde Alpine ifadesi bozulmaz.
func copyEmailExpr(email string) string {
	return "navigator.clipboard.writeText(" + strconv.Quote(email) + ").then(() => { copied = true; setTimeout(() => copied = false, 1800) }).catch(() => { copied = false })"
}
