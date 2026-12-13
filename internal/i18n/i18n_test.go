package i18n

import (
	"testing"
	"time"
)

func TestDateLabel(t *testing.T) {
	date := time.Date(2026, time.November, 12, 12, 0, 0, 0, time.Local)
	if got := DateLabel(TR, date); got != "12 Kas 2026" {
		t.Errorf("TR DateLabel = %q", got)
	}
	if got := DateLabel(EN, date); got != "12 Nov 2026" {
		t.Errorf("EN DateLabel = %q", got)
	}
}

func TestPaths(t *testing.T) {
	if got := ProjectPath(TR, "kamu-api"); got != "/projeler/kamu-api" {
		t.Errorf("TR ProjectPath = %q", got)
	}
	if got := ProjectPath(EN, "kamu-api"); got != "/en/work/kamu-api" {
		t.Errorf("EN ProjectPath = %q", got)
	}
	if got := PostPath(EN, "graceful-shutdown"); got != "/en/writing/graceful-shutdown" {
		t.Errorf("EN PostPath = %q", got)
	}
	if got := AboutPath(TR); got != "/hakkimda" {
		t.Errorf("TR AboutPath = %q", got)
	}
	if got := AboutPath(EN); got != "/en/about" {
		t.Errorf("EN AboutPath = %q", got)
	}
}

func TestStrings(t *testing.T) {
	if got := For(TR).NavWorks; got != "İşler" {
		t.Errorf("TR NavWorks = %q", got)
	}
	if got := For(EN).NavWorks; got != "Work" {
		t.Errorf("EN NavWorks = %q", got)
	}
	if got := For(EN).OGLocale; got != "en_US" {
		t.Errorf("EN OGLocale = %q", got)
	}
}
