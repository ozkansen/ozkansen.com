package seo

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/a-h/templ"
)

// JSONLD, verilen yapıyı güvenli bir application/ld+json script'ine çevirir.
func JSONLD(value any) templ.Component {
	body, err := json.Marshal(value)
	if err != nil {
		return templ.Raw("")
	}
	return templ.Raw(`<script type="application/ld+json">` + string(body) + `</script>`)
}

func Person(name, url, description string, sameAs []string) map[string]any {
	person := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "Person",
		"@id":         url + "#person",
		"name":        name,
		"url":         url,
		"description": description,
	}
	if len(sameAs) > 0 {
		person["sameAs"] = sameAs
	}
	return person
}

func WebSite(name, url, description string) map[string]any {
	return map[string]any{
		"@context":    "https://schema.org",
		"@type":       "WebSite",
		"name":        name,
		"url":         url,
		"description": description,
		"inLanguage":  "tr-TR",
		"publisher":   map[string]any{"@id": url + "#person"},
	}
}

func BlogPosting(title, description, url, image string, published time.Time, authorName, authorURL string) map[string]any {
	post := map[string]any{
		"@context":         "https://schema.org",
		"@type":            "BlogPosting",
		"headline":         title,
		"description":      description,
		"url":              url,
		"mainEntityOfPage": map[string]any{"@type": "WebPage", "@id": url},
		"datePublished":    published.Format(time.RFC3339),
		"dateModified":     published.Format(time.RFC3339),
		"inLanguage":       "tr-TR",
		"author":           map[string]any{"@type": "Person", "@id": authorURL + "#person", "name": authorName, "url": authorURL},
		"publisher":        map[string]any{"@type": "Person", "@id": authorURL + "#person", "name": authorName, "url": authorURL},
	}
	if image != "" {
		post["image"] = image
	}
	return post
}

func CreativeWork(name, description, url, image string, year int, authorName, authorURL string) map[string]any {
	work := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "CreativeWork",
		"name":        name,
		"description": description,
		"url":         url,
		"creator":     map[string]any{"@type": "Person", "@id": authorURL + "#person", "name": authorName, "url": authorURL},
		"inLanguage":  "tr-TR",
	}
	if image != "" {
		work["image"] = image
	}
	if year > 0 {
		work["dateCreated"] = fmt.Sprintf("%d", year)
	}
	return work
}

type Breadcrumb struct {
	Name string
	URL  string
}

func Breadcrumbs(items []Breadcrumb) map[string]any {
	elements := make([]map[string]any, 0, len(items))
	for index, item := range items {
		elements = append(elements, map[string]any{
			"@type":    "ListItem",
			"position": index + 1,
			"name":     item.Name,
			"item":     item.URL,
		})
	}
	return map[string]any{
		"@context":        "https://schema.org",
		"@type":           "BreadcrumbList",
		"itemListElement": elements,
	}
}
