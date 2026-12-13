package admin

import (
	"strconv"

	"ozkansen.com/internal/home"
)

func projectFormAction(project home.Project, isNew bool) string {
	if isNew {
		return "/admin/projeler"
	}
	return "/admin/projeler/" + project.ID
}

func postFormAction(post home.PostDetail, isNew bool) string {
	if isNew {
		return "/admin/yazilar"
	}
	return "/admin/yazilar/" + post.ID
}

func projectFormTitle(isNew bool) string {
	if isNew {
		return "Yeni proje"
	}
	return "Projeyi düzenle"
}

func postFormTitle(isNew bool) string {
	if isNew {
		return "Yeni yazı"
	}
	return "Yazıyı düzenle"
}

func copyMarkdownExpr(markdown string) string {
	return "navigator.clipboard.writeText(" + strconv.Quote(markdown) + ").then(() => { copied = true; setTimeout(() => copied = false, 1800) }).catch(() => { copied = false })"
}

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
