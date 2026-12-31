package handler

import (
	"net/http"
	"runtime"
)

// localPathAllowed reports whether a path taken from a request may be passed to
// the file system.
//
// Any web page can make the browser send a request to the local server, so on
// Windows a UNC path in the request (\\host\share) could make this process
// connect to a host of the page's choice and authenticate to it, even though
// the page cannot read the response. There are many ways to write such a path
// (//host/share, \\?\UNC\host\share, \??\UNC\...), so they are not listed:
// only absolute paths with a drive letter are allowed. Mapped network drives
// have one and work.
//
// It must be called before the first file access. On other systems no path has
// this effect, and all are allowed.
func localPathAllowed(goos, path string) bool {
	if goos != "windows" {
		return true
	}
	return len(path) >= 3 && isLetter(path[0]) && path[1] == ':' && (path[2] == '\\' || path[2] == '/')
}

// rejectLocalPath sends 403 and returns true if the path is not allowed.
func rejectLocalPath(w http.ResponseWriter, path string) bool {
	if localPathAllowed(runtime.GOOS, path) {
		return false
	}
	http.Error(w, `Forbidden: only paths with a drive letter (C:\...) can be opened; for a network share, use /smb/server/share/...`, http.StatusForbidden)
	return true
}
