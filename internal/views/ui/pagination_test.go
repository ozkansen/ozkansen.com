package ui

import (
	"reflect"
	"testing"
)

func TestPageNumbers(t *testing.T) {
	tests := []struct {
		page, total int
		want        []int
	}{
		{1, 1, []int{1}},
		{2, 3, []int{1, 2, 3}},
		{1, 10, []int{1, 2, 3, 4, 5}},
		{6, 10, []int{4, 5, 6, 7, 8}},
		{10, 10, []int{6, 7, 8, 9, 10}},
	}
	for _, test := range tests {
		if got := pageNumbers(test.page, test.total); !reflect.DeepEqual(got, test.want) {
			t.Errorf("pageNumbers(%d,%d) = %v, beklenen %v", test.page, test.total, got, test.want)
		}
	}
}

func TestPageURL(t *testing.T) {
	if got := pageURL("/yazilar", 1); got != "/yazilar" {
		t.Errorf("pageURL 1 = %q", got)
	}
	if got := pageURL("/yazilar", 3); got != "/yazilar?sayfa=3" {
		t.Errorf("pageURL 3 = %q", got)
	}
}
