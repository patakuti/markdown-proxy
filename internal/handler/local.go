package handler

import (
	"html/template"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/patakuti/markdown-proxy/internal/config"
	"github.com/patakuti/markdown-proxy/internal/csp"
	"github.com/patakuti/markdown-proxy/internal/markdown"
	tmpl "github.com/patakuti/markdown-proxy/internal/template"
)

type LocalHandler struct {
	cfg    *config.Config
	themes []string
}

func NewLocalHandler(cfg *config.Config, themes []string) *LocalHandler {
	return &LocalHandler{cfg: cfg, themes: themes}
}

func (h *LocalHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Extract the file path from the URL: /local/path/to/file → /path/to/file
	filePath := strings.TrimPrefix(r.URL.Path, "/local")
	if filePath == "" {
		filePath = "/"
	}

	// Strip leading "/" before Windows drive letter (e.g. /C:/path → C:/path)
	if len(filePath) >= 3 && filePath[0] == '/' && isLetter(filePath[1]) && filePath[2] == ':' {
		filePath = filePath[1:]
	}

	// Expand ~ to home directory
	if strings.HasPrefix(filePath, "/~/") {
		if home, err := os.UserHomeDir(); err == nil {
			filePath = home + filePath[2:]
		}
	} else if filePath == "/~" {
		if home, err := os.UserHomeDir(); err == nil {
			filePath = home
		}
	}

	// Clean the path to prevent directory traversal
	filePath = filepath.Clean(filePath)

	if rejectLocalPath(w, filePath) {
		return
	}

	f := &fileServer{
		cfg:    h.cfg,
		themes: h.themes,
		scheme: "local",
		urlFor: localURL,
		watch:  true,
		fail: func(w http.ResponseWriter, r *http.Request, err error) {
			if os.IsNotExist(err) {
				http.Error(w, "File not found: "+filePath, http.StatusNotFound)
			} else {
				http.Error(w, "Error accessing file: "+err.Error(), http.StatusInternalServerError)
			}
		},
	}
	f.serve(w, r, filePath)
}

// localURL returns the proxy URL for a local path.
func localURL(p string) string {
	return "/local/" + strings.TrimPrefix(filepath.ToSlash(p), "/")
}

// fileServer renders files and directories of the file system. It is shared by
// the handlers, which check the path before calling serve.
type fileServer struct {
	cfg    *config.Config
	themes []string
	scheme string                   // for links in documents, see markdown.RewriteLinks
	server string                   // same
	urlFor func(path string) string // proxy URL of a path
	watch  bool                     // reload the page when the file changes
	fail   func(w http.ResponseWriter, r *http.Request, err error)
}

func (h *fileServer) serve(w http.ResponseWriter, r *http.Request, path string) {
	info, err := os.Stat(path)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if info.IsDir() {
		h.serveDirectory(w, r, path)
		return
	}
	h.serveFile(w, r, path)
}

// watchPath returns the path to watch for live reload, or "" for none.
func (h *fileServer) watchPath(path string) string {
	if h.watch {
		return path
	}
	return ""
}

func (h *fileServer) serveFile(w http.ResponseWriter, r *http.Request, filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		h.fail(w, r, err)
		return
	}

	ext := strings.ToLower(filepath.Ext(filePath))

	// Text files: convert to HTML with line anchors
	if ext == ".txt" {
		htmlContent := markdown.ConvertText(data)
		page, err := tmpl.RenderMarkdown(&tmpl.PageData{
			Title:     filepath.Base(filePath),
			Content:   template.HTML(htmlContent),
			Theme:     h.cfg.Theme,
			Themes:    h.themes,
			Nonce:     csp.Nonce(r),
			WatchPath: h.watchPath(filePath),
		})
		if err != nil {
			http.Error(w, "Error rendering page: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}

	// Non-markdown files: serve as-is
	if ext != ".md" && ext != ".markdown" {
		contentType := mime.TypeByExtension(ext)
		if contentType == "" {
			contentType = http.DetectContentType(data)
		}
		writePassthrough(w, contentType, data)
		return
	}

	// Markdown file: convert to HTML
	htmlContent, err := markdown.Render(data, h.cfg.PlantUMLServer, h.scheme, h.server)
	if err != nil {
		http.Error(w, "Error converting markdown: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pd := &tmpl.PageData{
		Title:     filepath.Base(filePath),
		Content:   template.HTML(htmlContent),
		Theme:     h.cfg.Theme,
		Themes:    h.themes,
		Nonce:     csp.Nonce(r),
		WatchPath: h.watchPath(filePath),
	}
	enableTypeset(w, r, pd)
	page, err := tmpl.RenderMarkdown(pd)
	if err != nil {
		http.Error(w, "Error rendering page: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page)
}

func (h *fileServer) serveDirectory(w http.ResponseWriter, r *http.Request, dirPath string) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		h.fail(w, r, err)
		return
	}

	var dirEntries []tmpl.DirEntry

	// Add parent directory link if not at root
	// filepath.Dir returns the path itself for both Unix root (/) and Windows drive root (C:\)
	if filepath.Dir(dirPath) != dirPath {
		parent := filepath.Dir(dirPath)
		dirEntries = append(dirEntries, tmpl.DirEntry{
			Name:  "..",
			IsDir: true,
			URL:   h.urlFor(parent),
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		// Directories first, then files
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		// Skip hidden files
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		url := h.urlFor(filepath.Join(dirPath, entry.Name()))
		if entry.IsDir() && url != "" {
			url += "/"
		}
		dirEntries = append(dirEntries, tmpl.DirEntry{
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
			URL:   url,
		})
	}

	page, err := tmpl.RenderDirectory(&tmpl.DirPageData{
		Title:     dirPath,
		Path:      dirPath,
		Entries:   dirEntries,
		Theme:     h.cfg.Theme,
		Themes:    h.themes,
		Nonce:     csp.Nonce(r),
		WatchPath: h.watchPath(dirPath),
	})
	if err != nil {
		http.Error(w, "Error rendering directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page)
}

// isLetter reports whether c is an ASCII letter.
func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
