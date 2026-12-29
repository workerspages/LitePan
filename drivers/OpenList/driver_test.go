package openlist

import "testing"

func TestNormalizeAddress(t *testing.T) {
	t.Setenv("LITEPAN_OPENLIST_BASE_PATH", "/OpenList")
	cases := map[string]string{
		"127.0.0.1:5244":                 "http://127.0.0.1:5244/OpenList",
		"http://localhost:5244/":         "http://localhost:5244/OpenList",
		"http://127.0.0.1:5244/OpenList": "http://127.0.0.1:5244/OpenList",
		"https://openlist.example.com":   "https://openlist.example.com",
		"https://example.com/OpenList":   "https://example.com/OpenList",
		"http://192.168.1.2:5244":        "http://192.168.1.2:5244",
	}
	for in, want := range cases {
		if got := normalizeAddress(in); got != want {
			t.Errorf("normalizeAddress(%q) = %q, want %q", in, got, want)
		}
	}
}
