// Package smb handles the names of Windows network shares: the hosts the user
// allows, and the conversion between /smb/ URLs, user input and UNC paths.
// It never accesses the file system or the network.
package smb

import (
	"errors"
	"net/url"
	"strings"
)

// URLPrefix is the prefix of the proxy URLs for network shares.
const URLPrefix = "/smb/"

// ErrInvalidPath is returned for a path that does not name a file or directory
// in a share.
var ErrInvalidPath = errors.New("not a valid path in a network share")

// Path is a file or directory in a network share.
type Path struct {
	Host  string
	Share string
	Rest  []string // path elements below the share; empty for its top directory
	isDir bool     // written with a trailing separator
}

// ValidHost reports whether name can be allowed as a host. Besides host names
// and IPv4 addresses this accepts "wsl.localhost" and "wsl$". It excludes the
// names with a special meaning in UNC paths ("?", ".") and "host@SSL" (WebDAV).
func ValidHost(name string) bool {
	for _, c := range name {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '.', c == '-', c == '_', c == '$':
		default:
			return false
		}
	}
	return strings.Trim(name, ".") != ""
}

// SplitHosts splits a comma-separated list of hosts.
func SplitHosts(list string) []string {
	var hosts []string
	for _, h := range strings.Split(list, ",") {
		if h = strings.TrimSpace(h); h != "" {
			hosts = append(hosts, h)
		}
	}
	return hosts
}

// HostAllowed reports whether host is one of the allowed hosts. Names are
// compared as a whole, ignoring case.
func HostAllowed(allowed []string, host string) bool {
	if !ValidHost(host) {
		return false
	}
	for _, a := range allowed {
		if strings.EqualFold(a, host) {
			return true
		}
	}
	return false
}

// HostOf returns the first element of an unescaped "host/share/..." path.
func HostOf(p string) string {
	host, _, _ := strings.Cut(p, "/")
	return host
}

// Parse parses an unescaped, slash-separated "host/share/path" (what follows
// URLPrefix). Every element is checked, because the UNC path is made from them.
func Parse(p string) (Path, error) {
	isDir := strings.HasSuffix(p, "/")
	elems := strings.Split(strings.TrimSuffix(p, "/"), "/")
	if len(elems) < 2 || !ValidHost(elems[0]) {
		return Path{}, ErrInvalidPath
	}
	for _, e := range elems[1:] {
		if !validElem(e) {
			return Path{}, ErrInvalidPath
		}
	}
	// These are not directories but ways to talk to services on the host.
	switch strings.ToLower(elems[1]) {
	case "ipc$", "pipe", "mailslot":
		return Path{}, ErrInvalidPath
	}
	return Path{Host: elems[0], Share: elems[1], Rest: elems[2:], isDir: isDir || len(elems) == 2}, nil
}

// validElem reports whether e is a plain file or directory name on Windows.
func validElem(e string) bool {
	// Windows drops trailing dots and spaces, so "..", ". " and the like must
	// not get through.
	if strings.Trim(e, ". ") == "" {
		return false
	}
	for _, c := range e {
		if c < 0x20 || strings.ContainsRune(`<>:"/\|?*`, c) {
			return false
		}
	}
	return true
}

// FromInput converts what a user types or passes as an argument to a Path:
// \\host\share\path, //host/share/path or smb://host/share/path.
// ok is false if the input is not written in one of these ways.
func FromInput(s string) (p Path, ok bool, err error) {
	if len(s) >= 6 && strings.EqualFold(s[:6], "smb://") {
		s = s[6:]
	} else {
		s = strings.ReplaceAll(s, `\`, "/")
		if !strings.HasPrefix(s, "//") {
			return Path{}, false, nil
		}
		s = s[2:]
	}
	p, err = Parse(s)
	return p, true, err
}

// UNC returns the path in the form \\host\share\path. The top directory of a
// share ends with a separator, as the root of a drive does.
func (p Path) UNC() string {
	return `\\` + p.Host + `\` + p.Share + `\` + strings.Join(p.Rest, `\`)
}

// ShareURL returns the escaped "host/share", for links from the top of the share.
func (p Path) ShareURL() string {
	return escape(p.Host) + "/" + escape(p.Share)
}

// URL returns the escaped proxy URL path.
func (p Path) URL() string {
	u := URLPrefix + p.ShareURL()
	for _, e := range p.Rest {
		u += "/" + escape(e)
	}
	if p.isDir {
		u += "/"
	}
	return u
}

// escape escapes a path element. "&" is escaped too: on Windows the URL is
// opened with "cmd /c start", where it would end the command.
func escape(e string) string {
	return strings.ReplaceAll(url.PathEscape(e), "&", "%26")
}
