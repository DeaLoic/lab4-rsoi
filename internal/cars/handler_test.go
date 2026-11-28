package cars

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPagination(t *testing.T) {
	cases := []struct {
		name        string
		query       string
		wantPage    int
		wantSize    int
		wantShowAll bool
		wantErr     bool
	}{
		{"defaults when no params", "", 1, 10, false, false},
		{"explicit valid params", "page=2&size=50&showAll=true", 2, 50, true, false},
		{"showAll numeric form", "showAll=1", 1, 10, true, false},
		{"page below minimum", "page=0", 0, 0, false, true},
		{"page not a number", "page=abc", 0, 0, false, true},
		{"size zero", "size=0", 0, 0, false, true},
		{"size above maximum", "size=101", 0, 0, false, true},
		{"showAll not a bool", "showAll=yes", 0, 0, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/cars?"+tc.query, nil)
			page, size, showAll, err := pagination(req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got page=%d size=%d showAll=%v", page, size, showAll)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if page != tc.wantPage || size != tc.wantSize || showAll != tc.wantShowAll {
				t.Fatalf("got page=%d size=%d showAll=%v, want %d/%d/%v",
					page, size, showAll, tc.wantPage, tc.wantSize, tc.wantShowAll)
			}
		})
	}
}
