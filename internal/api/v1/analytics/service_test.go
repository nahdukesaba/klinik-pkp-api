package analytics

import (
	"testing"
	"time"
)

func TestNormalizePath(t *testing.T) {
	cases := []struct {
		in     string
		want   string
		wantOK bool
	}{
		{"/", "/", true},
		{"/penerimaan-bsps/", "/penerimaan-bsps", true},
		{"/berita/12?ref=home#top", "/berita/12", true},
		{"/admin/users", "", false},
		{"/api/ext/rusun", "", false},
		{"/_next/static/chunk.js", "", false},
		{"no-leading-slash", "", false},
		{"", "", false},
	}

	for _, tc := range cases {
		got, ok := NormalizePath(tc.in)
		if got != tc.want || ok != tc.wantOK {
			t.Fatalf("NormalizePath(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestClassifyDevice(t *testing.T) {
	if got := ClassifyDevice("Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)"); got != "mobile" {
		t.Fatalf("expected mobile, got %q", got)
	}
	if got := ClassifyDevice("Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X)"); got != "tablet" {
		t.Fatalf("expected tablet, got %q", got)
	}
	if got := ClassifyDevice("Mozilla/5.0 (compatible; Googlebot/2.1)"); got != "bot" {
		t.Fatalf("expected bot, got %q", got)
	}
	if got := ClassifyDevice("Mozilla/5.0 (Windows NT 10.0; Win64; x64)"); got != "desktop" {
		t.Fatalf("expected desktop, got %q", got)
	}
}

func TestHashVisitorDailyRotation(t *testing.T) {
	day1 := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	h1 := HashVisitor("1.2.3.4", "UA", day1)
	h2 := HashVisitor("1.2.3.4", "UA", day1)
	h3 := HashVisitor("1.2.3.4", "UA", day2)
	if h1 != h2 {
		t.Fatalf("expected same hash on same day")
	}
	if h1 == h3 {
		t.Fatalf("expected hash to rotate on next UTC day")
	}
}
