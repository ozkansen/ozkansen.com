package layout

// Meta, public sayfaların head/SEO bilgisini taşır. Boş alanlar basılmaz.
type Meta struct {
	Title              string
	Description        string
	Name               string
	Canonical          string
	PersonURL          string
	OGImage            string
	OGType             string
	GoogleVerification string
	BingVerification   string
	NoIndex            bool
}

func ogType(value string) string {
	if value == "" {
		return "website"
	}
	return value
}

func twitterCard(image string) string {
	if image == "" {
		return "summary"
	}
	return "summary_large_image"
}
