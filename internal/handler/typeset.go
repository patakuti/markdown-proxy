package handler

import (
	"net/http"

	"github.com/patakuti/markdown-proxy/internal/csp"
	tmpl "github.com/patakuti/markdown-proxy/internal/template"
)

// enableTypeset marks a Markdown page as one that has a typeset mode, and
// turns the mode on when the request asks for it with ?mode=typeset.
// The typeset page needs a wider connect-src (see csp.AllowStylesheetFetch),
// so its CSP header is replaced here; every other response keeps the default.
func enableTypeset(w http.ResponseWriter, r *http.Request, pd *tmpl.PageData) {
	pd.TypesetAvailable = true
	if r.URL.Query().Get("mode") == "typeset" {
		pd.Typeset = true
		csp.AllowStylesheetFetch(w, r)
	}
}
