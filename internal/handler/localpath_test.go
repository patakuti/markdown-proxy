package handler

import (
	"net/url"
	"runtime"
	"strings"
	"testing"
)

var uncPaths = []string{
	`\\host\share\a.md`, `//host/share/a.md`, `/\host\share`, `\/host/share`,
	`\\\host\share`, `/\\host\share`,
	`\\?\UNC\host\share`, `\\.\UNC\host\share`, `//?/UNC/host/share`, `\??\UNC\host\share`,
	`\\host@SSL\DavWWWRoot\x`,
}

func TestLocalPathAllowed(t *testing.T) {
	for _, p := range []string{`C:\docs\a.md`, `C:/docs/a.md`, `z:\a.md`, `C:\`} {
		if !localPathAllowed("windows", p) {
			t.Errorf("windows: %q must be allowed", p)
		}
	}
	for _, p := range append([]string{"", `\`, "/", `\docs\a.md`, "docs", "C:", "C:a.md", `1:\a`, `\\?\C:\a.md`}, uncPaths...) {
		if localPathAllowed("windows", p) {
			t.Errorf("windows: %q must be rejected", p)
		}
	}
	for _, p := range []string{"/home/a.md", `/\\host\share`, "a.md"} {
		if !localPathAllowed("linux", p) {
			t.Errorf("linux: %q must be allowed", p)
		}
	}
}

// The handlers must reject UNC paths on Windows. The status is 403 only when
// the check comes before the file access (404 or 500 otherwise).
func TestHandlersRejectUNC(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("UNC paths exist only on Windows")
	}
	for _, p := range uncPaths {
		p = strings.Replace(p, "host", "unc-test.invalid", 1)
		if rec := get(newLocal(), "/local/"+url.PathEscape(p)); rec.Code != 403 {
			t.Errorf("/local/ %q: status %d", p, rec.Code)
		}
		if rec := get(newLocal(), "/local"+url.PathEscape(p)); rec.Code != 403 {
			t.Errorf("/local %q: status %d", p, rec.Code)
		}
		if rec := get(NewSSEHandler(), "/_sse?path="+url.QueryEscape(p)); rec.Code != 403 {
			t.Errorf("/_sse %q: status %d", p, rec.Code)
		}
	}
}
