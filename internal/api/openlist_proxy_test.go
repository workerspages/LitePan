package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCombinedEntryBypass(t *testing.T) {
	var gotPath, gotHost, gotMethod string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotHost, gotMethod = r.URL.Path, r.Host, r.Method
		_, _ = io.WriteString(w, "openlist")
	}))
	defer upstream.Close()
	t.Setenv("LITEPAN_OPENLIST_PROXY_TARGET", upstream.URL)
	handler := combinedEntryBypass(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "litepan")
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.com/OpenList/", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "openlist" || gotPath != "/OpenList/" || gotHost != "example.com" {
		t.Fatalf("proxy = %d %q path=%q host=%q", rec.Code, rec.Body.String(), gotPath, gotHost)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("PROPFIND", "https://example.com/OpenList/dav/", nil))
	if rec.Code != http.StatusOK || gotMethod != "PROPFIND" || gotPath != "/OpenList/dav/" {
		t.Fatalf("webdav proxy = %d method=%q path=%q", rec.Code, gotMethod, gotPath)
	}

	for path, want := range map[string]string{
		"/LitePan":          "/",
		"/LitePan/":         "/",
		"/LitePan/settings": "/settings",
	} {
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.com"+path+"?x=1", nil))
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != want+"?x=1" {
			t.Fatalf("%s redirect = %d %q", path, rec.Code, rec.Header().Get("Location"))
		}
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.com/", nil))
	if rec.Body.String() != "litepan" {
		t.Fatalf("root = %q", rec.Body.String())
	}
}
