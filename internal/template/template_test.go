package template

import (
	"regexp"
	"strings"
	"testing"
)

var (
	scriptTagRe  = regexp.MustCompile(`(?i)<script[^>]*>`)
	inlineHandRe = regexp.MustCompile(`(?i)\son[a-z]+\s*=`)
)

// Under the CSP (script-src 'nonce-...') every script needs the nonce and
// inline event handlers / javascript: URLs do not run.
func checkCSPCompatible(t *testing.T, name string, page []byte) {
	t.Helper()
	s := string(page)
	tags := scriptTagRe.FindAllString(s, -1)
	if len(tags) == 0 {
		t.Fatalf("%s: no script tags found", name)
	}
	for _, tag := range tags {
		if !strings.Contains(tag, `nonce="TESTNONCE"`) {
			t.Errorf("%s: script without nonce: %s", name, tag)
		}
	}
	if inlineHandRe.MatchString(s) {
		t.Errorf("%s: inline event handler found: %s", name, inlineHandRe.FindString(s))
	}
	if strings.Contains(strings.ToLower(s), "javascript:") {
		t.Errorf("%s: javascript: URL found", name)
	}
}

func TestPagesAreCSPCompatible(t *testing.T) {
	themes := []string{"github", "dark"}
	md, err := RenderMarkdown(&PageData{Title: "a.md", Theme: "github", Themes: themes, WatchPath: "/tmp/a.md", Nonce: "TESTNONCE"})
	if err != nil {
		t.Fatal(err)
	}
	checkCSPCompatible(t, "markdown", md)

	dir, err := RenderDirectory(&DirPageData{Title: "d", Path: "/d", Theme: "github", Themes: themes, WatchPath: "/d", Nonce: "TESTNONCE"})
	if err != nil {
		t.Fatal(err)
	}
	checkCSPCompatible(t, "directory", dir)

	e, err := RenderError(&ErrorPageData{Title: "e", Theme: "github", Themes: themes, Status: 403, Message: "m", Nonce: "TESTNONCE"})
	if err != nil {
		t.Fatal(err)
	}
	checkCSPCompatible(t, "error", e)
}

// External scripts and stylesheets must be pinned to an exact version with SRI.
func TestCDNResourcesArePinnedWithSRI(t *testing.T) {
	page, err := RenderMarkdown(&PageData{Title: "a.md", Theme: "github", Nonce: "TESTNONCE"})
	if err != nil {
		t.Fatal(err)
	}
	tagRe := regexp.MustCompile(`(?i)<(?:script|link)[^>]*https?://[^>]*>`)
	tags := tagRe.FindAllString(string(page), -1)
	if len(tags) == 0 {
		t.Fatal("no external resources found")
	}
	versionRe := regexp.MustCompile(`@\d+\.\d+\.\d+/`)
	for _, tag := range tags {
		if !strings.Contains(tag, `integrity="sha384-`) || !strings.Contains(tag, `crossorigin="anonymous"`) {
			t.Errorf("external resource without SRI: %s", tag)
		}
		if !versionRe.MatchString(tag) {
			t.Errorf("external resource without exact version: %s", tag)
		}
	}
}

func TestWideToggle(t *testing.T) {
	md, err := RenderMarkdown(&PageData{Title: "a.md", Theme: "github", Nonce: "TESTNONCE"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`class="toolbar-link wide-toggle"`, "html.wide .markdown-body", "mdproxy_wide", `[aria-pressed="true"]::after`} {
		if !strings.Contains(string(md), want) {
			t.Errorf("markdown page: missing %q", want)
		}
	}
	dir, err := RenderDirectory(&DirPageData{Title: "d", Path: "/d", Theme: "github", Nonce: "TESTNONCE"})
	if err != nil {
		t.Fatal(err)
	}
	e, err := RenderError(&ErrorPageData{Title: "e", Theme: "github", Status: 403, Message: "m", Nonce: "TESTNONCE"})
	if err != nil {
		t.Fatal(err)
	}
	for name, page := range map[string][]byte{"directory": dir, "error": e} {
		if strings.Contains(string(page), "wide-toggle") {
			t.Errorf("%s page must not have the Wide toggle", name)
		}
	}
}

func TestTypesetMode(t *testing.T) {
	base := PageData{Title: "a.md", Theme: "github", Themes: []string{"github"}, WatchPath: "/tmp/a.md", Nonce: "TESTNONCE", TypesetAvailable: true}

	// Normal mode: only the link to the typeset mode is added.
	normal, err := RenderMarkdown(&base)
	if err != nil {
		t.Fatal(err)
	}
	n := string(normal)
	if !strings.Contains(n, `href="?mode=typeset"`) {
		t.Error("normal page: missing the link to the typeset mode")
	}
	for _, bad := range []string{"pagedjs", "PagedConfig", "typeset-root", "typeset-notice", `class="typeset"`, "need reload", "typesetLoad"} {
		if strings.Contains(n, bad) {
			t.Errorf("normal page must not contain %q", bad)
		}
	}
	if !strings.Contains(n, "location.reload()") {
		t.Error("normal page: live reload must still reload the page")
	}

	// Typeset mode.
	ts := base
	ts.Typeset = true
	page, err := RenderMarkdown(&ts)
	if err != nil {
		t.Fatal(err)
	}
	checkCSPCompatible(t, "typeset", page)
	s := string(page)
	for _, want := range []string{
		`<html lang="en" class="typeset" data-typeset="rendering">`,
		"window.PagedConfig", `src="` + PagedJSPath + `"`, `id="typeset-root"`, `id="typeset-notice"`,
		`class="mode-opt normal-link"`, `aria-current="true">Typeset</span>`, "need reload", "@page { size: A4; margin: 20mm; }",
		"data-pagedjs-ignore", "typeset-done", "mdproxyScrollToHash",
		// Keeps absolutely positioned content in the page column (print is
		// shrunk otherwise).
		"html.typeset .markdown-body { position: relative;",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("typeset page: missing %q", want)
		}
	}
	if strings.Contains(s, `href="?mode=typeset"`) {
		t.Error("typeset page must not link to itself")
	}
	if strings.Contains(s, "es.onmessage = function(e) {\n    if (e.data === 'reload') {\n      location.reload();") {
		t.Error("typeset page must not reload on change")
	}
	// The default @page must precede the theme CSS so that a theme can override it.
	if strings.Index(s, "@page { size: A4") > strings.Index(s, `id="theme-css"`) {
		t.Error("the default @page must come before the theme CSS")
	}

	// Pages without a typeset mode (.txt: TypesetAvailable is false) get no link.
	txt := base
	txt.TypesetAvailable = false
	page, err = RenderMarkdown(&txt)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), "typeset") {
		t.Error("page without typeset mode must not mention it")
	}
	dir, _ := RenderDirectory(&DirPageData{Title: "d", Path: "/d", Theme: "github", Nonce: "TESTNONCE"})
	e, _ := RenderError(&ErrorPageData{Title: "e", Theme: "github", Status: 403, Message: "m", Nonce: "TESTNONCE"})
	for name, p := range map[string][]byte{"directory": dir, "error": e} {
		if strings.Contains(string(p), "typeset") {
			t.Errorf("%s page must not mention the typeset mode", name)
		}
	}
}

func TestPagedJSIsBundled(t *testing.T) {
	if len(PagedJS()) < 100000 || !strings.Contains(string(PagedJS()[:200]), "Paged.js") {
		t.Errorf("bundled Paged.js looks wrong (%d bytes)", len(PagedJS()))
	}
}

func TestFitOversizedContent(t *testing.T) {
	base := PageData{Title: "a.md", Theme: "github", Themes: []string{"github"}, Nonce: "TESTNONCE", TypesetAvailable: true}

	// Normal mode: figures are fitted by CSS (100vh is the page in print),
	// tables by the matchMedia('print') script. Only @media print is touched.
	normal, err := RenderMarkdown(&base)
	if err != nil {
		t.Fatal(err)
	}
	n := string(normal)
	for _, want := range []string{
		"white-space: pre-wrap",
		"max-height: calc(100vh -",
		"matchMedia('print')",
		"--fit-pad",
		"--fit-reserve",
		"'beforeprint'",
	} {
		if !strings.Contains(n, want) {
			t.Errorf("normal page: missing %q", want)
		}
	}
	for _, bad := range []string{"--fit-w", "FitHandler", "data-fit-w", "keep-with-next"} {
		if strings.Contains(n, bad) {
			t.Errorf("normal page must not contain %q", bad)
		}
	}
	// The rules for images must be inside @media print: the screen view is unchanged.
	i := strings.Index(n, "max-height: calc(100vh -")
	if j := strings.LastIndex(n[:i], "@media"); j < 0 || !strings.HasPrefix(n[j:], "@media print") {
		t.Error("normal page: the figure rules must be inside @media print")
	}

	// Typeset mode: vh is the screen's there, so the size comes from Paged.js.
	ts := base
	ts.Typeset = true
	typeset, err := RenderMarkdown(&ts)
	if err != nil {
		t.Fatal(err)
	}
	s := string(typeset)
	for _, want := range []string{"white-space: pre-wrap", "overflow: visible !important", "FitHandler", "data-fit-w", "var(--fit-w", "var(--fit-h", "--fit-pad", "--fit-reserve", "keepHeadingsWithNext", "keep-with-next"} {
		if !strings.Contains(s, want) {
			t.Errorf("typeset page: missing %q", want)
		}
	}
	for _, bad := range []string{"max-height: calc(100vh -", "matchMedia('print')"} {
		if strings.Contains(s, bad) {
			t.Errorf("typeset page must not contain %q", bad)
		}
	}
}
