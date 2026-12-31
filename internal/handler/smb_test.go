package handler

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/patakuti/markdown-proxy/internal/config"
	"github.com/patakuti/markdown-proxy/internal/csp"
	"github.com/patakuti/markdown-proxy/internal/smb"
)

func getSMB(h http.Handler, url, site string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", url, nil)
	if site != "" {
		r.Header.Set("Sec-Fetch-Site", site)
	}
	rec := httptest.NewRecorder()
	csp.Middleware(h).ServeHTTP(rec, r)
	return rec
}

// A request that fails a check must not reach the code that accesses the share.
func TestSMB_Checks(t *testing.T) {
	tests := []struct {
		name, goos, hosts, url, site string
		status                       int
		opened                       string
	}{
		{"typed", "windows", "fs", "/smb/fs/docs/a.md", "none", 200, `\\fs\docs\a.md`},
		{"link in a page", "windows", "x,FS", "/smb/fs/docs/a%20b.md", "same-origin", 200, `\\fs\docs\a b.md`},
		{"disabled by default", "windows", "", "/smb/fs/docs/a.md", "none", 403, ""},
		{"host not allowed", "windows", "fs", "/smb/evil.example.com/s/x.png", "same-origin", 403, ""},
		{"cross-site, allowed host", "windows", "fs", "/smb/fs/docs/a.md", "cross-site", 403, ""},
		{"same-site (other port)", "windows", "fs", "/smb/fs/docs/a.md", "same-site", 403, ""},
		{"no Sec-Fetch-Site", "windows", "fs", "/smb/fs/docs/a.md", "", 403, ""},
		{"escaped separators", "windows", "fs", "/smb/%5C%5Cevil/s/x", "none", 400, ""},
		{"escaped separators in the path", "windows", "fs", "/smb/fs/docs/..%5C..%5Cx", "none", 400, ""},
		{"device path", "windows", "fs", "/smb/%3F/UNC/evil/s", "none", 400, ""},
		{"no share", "windows", "fs", "/smb/fs/", "none", 400, ""},
		{"no host", "windows", "fs", "/smb/", "none", 400, ""},
		{"not Windows", "linux", "fs", "/smb/fs/docs/a.md", "none", 404, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewSMBHandler(&config.Config{Theme: "github", SMBHosts: smb.SplitHosts(tt.hosts)}, nil)
			h.goos = tt.goos
			opened := ""
			h.open = func(w http.ResponseWriter, r *http.Request, p smb.Path) { opened = p.UNC() }
			rec := getSMB(h, tt.url, tt.site)
			if rec.Code != tt.status || opened != tt.opened {
				t.Errorf("status %d, opened %q; want %d, %q", rec.Code, opened, tt.status, tt.opened)
			}
		})
	}
}

func TestSMB_NotAllowedPage(t *testing.T) {
	h := NewSMBHandler(&config.Config{Theme: "github"}, nil)
	h.goos = "windows"
	body := getSMB(h, "/smb/nas/docs/a.md", "none").Body.String()
	for _, want := range []string{"was not contacted", `"smb-hosts": ["nas"]`, "Restart"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in:\n%s", want, body)
		}
	}
}

// Reads a real share: the administrative share of this machine.
func TestSMB_RealShare(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows only")
	}
	dir := t.TempDir()
	unc := `\\localhost\` + strings.Replace(dir, ":", "$", 1)
	if _, err := os.Stat(unc); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("CI must be able to read %s: %v", unc, err)
		}
		t.Skipf("cannot read %s: %v", unc, err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "a#1.md", "# Title\n\n[abs](/x.md) ![i](i.png)\n")
	write(t, dir, "t.txt", "text")

	h := NewSMBHandler(&config.Config{Theme: "github", SMBHosts: []string{"localhost"}}, []string{"github"})
	p, _, err := smb.FromInput(unc)
	if err != nil {
		t.Fatal(err)
	}
	top := p.URL()
	share := "/smb/localhost/" + dir[:1] + "$/"

	check := func(url string, status int, wants ...string) string {
		t.Helper()
		rec := getSMB(h, url, "none")
		body := rec.Body.String()
		if rec.Code != status {
			t.Fatalf("%s: status %d:\n%s", url, rec.Code, body)
		}
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s: missing %q", url, want)
			}
		}
		if strings.Contains(body, "/_sse") {
			t.Errorf("%s: must not use live reload", url)
		}
		return body
	}
	check(top+"/a%231.md", 200, `<h1 id="title">`, `href="`+share+`x.md"`)
	check(top+"/a%231.md?mode=typeset", 200, "PagedConfig")
	check(top+"/t.txt", 200, "text")
	parent := top[:strings.LastIndex(top, "/")]
	check(top+"/", 200, `href="`+top+`/a%231.md"`, `href="`+top+`/sub%20dir/"`, `href="`+parent+`"`)
	if body := check(share, 200, `href="`+share+`Windows/"`); strings.Contains(body, ">..<") {
		t.Error("the top of a share must have no parent link")
	}
	check(top+"/nope.md", 404, "Explorer")
	// Windows has an error of its own for a missing share (ERROR_BAD_NET_NAME).
	check("/smb/localhost/no-such-share-x/a.md", 502, "no-such-share-x", "Explorer")
}
