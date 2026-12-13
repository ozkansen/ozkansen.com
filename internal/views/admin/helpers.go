package admin

func navClass(active bool) string {
	if active {
		return "border-b border-accent py-1 text-ink"
	}
	return "border-b border-transparent py-1 text-muted hover:border-rule-strong hover:text-ink"
}

func nextPostStatus(status string) string {
	if status == "published" {
		return "draft"
	}
	return "published"
}

func nextPostLabel(status string) string {
	if status == "published" {
		return "Taslağa al"
	}
	return "Yayınla"
}
