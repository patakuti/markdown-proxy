package csp

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestMiddleware(t *testing.T) {
	var got string
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = Nonce(r) }))

	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest("GET", "/", nil))
	first := got
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest("GET", "/", nil))

	if first == "" || first == got {
		t.Errorf("nonce must be non-empty and differ per request: %q %q", first, got)
	}
	header := rec1.Header().Get("Content-Security-Policy")
	if !strings.Contains(header, "script-src 'nonce-"+first+"';") {
		t.Errorf("header does not carry the request nonce: %s", header)
	}
	for _, want := range []string{"default-src 'none'", "connect-src 'self'", "frame-ancestors 'none'", "object-src 'none'"} {
		if !strings.Contains(header, want) {
			t.Errorf("header missing %q: %s", want, header)
		}
	}
	if strings.Contains(header, "script-src 'unsafe-inline'") || strings.Contains(header, "unsafe-eval") {
		t.Errorf("script-src must not allow unsafe-inline/eval: %s", header)
	}
}

func TestAllowStylesheetFetch(t *testing.T) {
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("mode") == "typeset" {
			AllowStylesheetFetch(w, r)
		}
	}))
	normal := httptest.NewRecorder()
	h.ServeHTTP(normal, httptest.NewRequest("GET", "/", nil))
	typeset := httptest.NewRecorder()
	h.ServeHTTP(typeset, httptest.NewRequest("GET", "/?mode=typeset", nil))

	n := normal.Header().Get("Content-Security-Policy")
	ts := typeset.Header().Get("Content-Security-Policy")
	if !strings.Contains(n, "connect-src 'self';") {
		t.Errorf("default policy must keep connect-src 'self' only: %s", n)
	}
	if !strings.Contains(ts, "connect-src 'self' https://cdn.jsdelivr.net;") {
		t.Errorf("typeset policy must allow the pinned CDN in connect-src: %s", ts)
	}
	// Everything except connect-src and the nonce is identical.
	nonceRe := regexp.MustCompile(`nonce-[^']+`)
	want := nonceRe.ReplaceAllString(n, "nonce-X")
	got := nonceRe.ReplaceAllString(strings.Replace(ts, "connect-src 'self' https://cdn.jsdelivr.net;", "connect-src 'self';", 1), "nonce-X")
	if want != got {
		t.Errorf("typeset policy differs from the default beyond connect-src:\n%s\n%s", n, ts)
	}
	if !strings.Contains(ts, "script-src 'nonce-") || strings.Contains(ts, "unsafe-eval") {
		t.Errorf("script-src must stay nonce-only: %s", ts)
	}
}
