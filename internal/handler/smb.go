package handler

import (
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"runtime"
	"strings"

	"github.com/patakuti/markdown-proxy/internal/config"
	"github.com/patakuti/markdown-proxy/internal/csp"
	"github.com/patakuti/markdown-proxy/internal/smb"
	tmpl "github.com/patakuti/markdown-proxy/internal/template"
)

// SMBHandler serves files in Windows network shares (/smb/host/share/path).
//
// Windows may send the user's credentials to any host it connects to, whether
// or not the access succeeds, and any web page or Markdown document can cause a
// request to this server. So nothing is accessed until the request has passed
// all checks, and only hosts that the user has allowed are connected to. The
// Sec-Fetch-Site check is secondary: a redirect from another site to a typed
// URL, and images in a rendered document, pass it.
type SMBHandler struct {
	cfg    *config.Config
	themes []string
	goos   string
	open   func(w http.ResponseWriter, r *http.Request, p smb.Path) // replaced in tests
}

func NewSMBHandler(cfg *config.Config, themes []string) *SMBHandler {
	h := &SMBHandler{cfg: cfg, themes: themes, goos: runtime.GOOS}
	h.open = h.serve
	return h
}

func (h *SMBHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.goos != "windows" {
		h.renderError(w, r, http.StatusNotFound, "Not Available",
			"Network shares can be opened by name only on Windows.",
			"Mount the share and open the file by its local path.")
		return
	}

	switch r.Header.Get("Sec-Fetch-Site") {
	case "none", "same-origin":
	default:
		h.renderError(w, r, http.StatusForbidden, "Blocked",
			"This request came from another site, or the browser did not say where it came from. Network shares are not opened that way.",
			"If you trust the link, copy its URL and paste it into the address bar.")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, smb.URLPrefix)
	host := smb.HostOf(path)
	if !smb.HostAllowed(h.cfg.SMBHosts, host) {
		if !smb.ValidHost(host) {
			h.renderInvalidPath(w, r)
			return
		}
		h.renderError(w, r, http.StatusForbidden, "Server Not Allowed",
			"The server \""+host+"\" is not allowed, so it was not contacted.",
			template.HTML(`If you know and trust this server, add it to <code>smb-hosts</code> in the configuration file: <code>"smb-hosts": ["`+template.HTMLEscapeString(host)+`"]</code>. Or start markdown-proxy with <code>-smb-hosts</code>.`),
			"Restart markdown-proxy after changing the setting.",
			"Do not allow a server you do not know: Windows may send your credentials to it.")
		return
	}

	p, err := smb.Parse(path)
	if err != nil {
		h.renderInvalidPath(w, r)
		return
	}
	h.open(w, r, p)
}

// serve accesses the share.
func (h *SMBHandler) serve(w http.ResponseWriter, r *http.Request, p smb.Path) {
	f := &fileServer{
		cfg:    h.cfg,
		themes: h.themes,
		scheme: "smb",
		server: p.ShareURL(),
		urlFor: smbURL,
		fail:   h.renderAccessError,
	}
	f.serve(w, r, p.UNC())
}

// smbURL returns the proxy URL for a UNC path made from a smb.Path.
func smbURL(unc string) string {
	p, _, err := smb.FromInput(unc)
	if err != nil {
		// A name that cannot be opened through a URL.
		return ""
	}
	return p.URL()
}

func (h *SMBHandler) renderInvalidPath(w http.ResponseWriter, r *http.Request) {
	h.renderError(w, r, http.StatusBadRequest, "Invalid Path",
		"The path must have the form /smb/server/share/path.",
		"The list of shares of a server cannot be shown: add the name of the share.")
}

func (h *SMBHandler) renderAccessError(w http.ResponseWriter, r *http.Request, err error) {
	status, title := http.StatusBadGateway, "Could Not Open"
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// Windows reports an unreachable host this way, too.
		status, title = http.StatusNotFound, "Not Found"
	case errors.Is(err, fs.ErrPermission):
		status, title = http.StatusForbidden, "Access Denied"
	}
	h.renderError(w, r, status, title, err.Error(),
		"Open the share in Explorer first. If it asks for a user name and password, enter them there: markdown-proxy uses the connection of Windows.",
		"Check the name of the server, the share and the file, and that the server can be reached.")
}

func (h *SMBHandler) renderError(w http.ResponseWriter, r *http.Request, status int, title, message string, hints ...template.HTML) {
	page, err := tmpl.RenderError(&tmpl.ErrorPageData{
		Title:   title,
		Theme:   h.cfg.Theme,
		Themes:  h.themes,
		Nonce:   csp.Nonce(r),
		Status:  status,
		Message: message,
		Hints:   hints,
	})
	if err != nil {
		http.Error(w, message, status)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write(page)
}
