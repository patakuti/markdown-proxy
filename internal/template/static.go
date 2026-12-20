package template

import _ "embed"

// pagedJS is the bundled Paged.js polyfill (MIT, https://pagedjs.org/),
// used by the typeset mode. The license is kept next to it as static/js/paged.LICENSE.
//
//go:embed static/js/paged.polyfill.min.js
var pagedJS []byte

// PagedJS returns the bundled Paged.js script.
func PagedJS() []byte { return pagedJS }

// PagedJSPath is the URL path the server serves PagedJS at.
const PagedJSPath = "/_static/paged.polyfill.min.js"
