[← Back to README](../README.md)

# Usage Reference

Command-line options, URL scheme, configuration, themes, operation modes, access logging, live reload, printing oversized content, typeset mode and math rendering.

## URL Scheme

| Type | URL Format |
|------|-----------|
| Top page | `http://localhost:9080/` |
| Local file | `http://localhost:9080/local/path/to/file.md` |
| Local directory | `http://localhost:9080/local/path/to/dir/` |
| Local file (Windows) | `http://localhost:9080/local/C:/path/to/file.md` (a drive letter is required; mapped network drives work) |
| Network share (Windows) | `http://localhost:9080/smb/server/share/path/to/file.md` (see [Network Shares](#network-shares-windows)) |
| Remote (HTTP) | `http://localhost:9080/http/server/path/to/file.md` |
| Remote (HTTPS) | `http://localhost:9080/https/server/path/to/file.md` |
| GitHub repo | `http://localhost:9080/https/github.com/user/repo/blob/main/README.md` |

### Line Anchor Links

Markdown and text files support line-level linking using the `file:line` syntax:

- `[text](foo.md:12)` — rewritten to a link to `foo.md#L12` (line 12 of `foo.md`)
- `[text](foo.md:12-34)` — rewritten to `foo.md#L12-L34` (lines 12–34)
- `[text](foo.txt:12)` — rewritten to `foo.txt#L12` (line 12 of `foo.txt`)
- `<a href="foo.md:12">text</a>` — same, using raw HTML

When navigating to a line anchor (`#L12` or `#L12-L34`), the page scrolls to the target line and highlights the surrounding content. For text files, individual lines are highlighted; for Markdown files, the containing block element is highlighted. Highlighting is hidden in print output.

## Command Line

```bash
markdown-proxy [options] [file-or-url]
```

When `file-or-url` is provided:
- **Local file**: Opens the file via the proxy (relative paths are resolved automatically)
  - `markdown-proxy README.md`
  - `markdown-proxy ../docs/design.md`
  - `markdown-proxy /absolute/path/to/file.md`
- **Remote URL**: Opens the URL via the proxy
  - `markdown-proxy https://github.com/user/repo`
- **Network share** (Windows): Opens the file by its UNC path, see [Network Shares](#network-shares-windows)
  - `markdown-proxy \\server\share\file.md`
- If the server is not already running, it is started automatically in the background
- The file is opened in the default browser (`xdg-open` on Linux, `start` on Windows, `open` on macOS)
- With `-no-browser`, the browser is not opened. The proxy URL is printed instead, and if the server is not running it is started in the foreground (useful on WSL2 or other environments where opening a browser from the shell does not work)
  - `markdown-proxy -no-browser README.md`
  - If the server is already running, the URL is printed and the command exits
  - Without `file-or-url`, the server already runs in the foreground without opening a browser, so the flag has no effect

### Options

> **Note:** Options use a single dash (e.g., `-port`) following Go's `flag` package convention. Double dashes (`--port`) also work.

| Flag | Description | Default |
|------|-------------|---------|
| `-port`, `-p` | Listen port | `9080` |
| `-listen` | Bind address (`127.0.0.1` for local, `0.0.0.0` for remote) | `127.0.0.1` |
| `-theme` | Default CSS theme name (any file in the themes directory) | `github` |
| `-plantuml-server` | PlantUML server URL | (disabled) |
| `-smb-hosts` | Comma-separated servers whose network shares may be opened (Windows) | (disabled) |
| `-auth-token` | Authentication token (required in remote mode) | |
| `-auth-cookie-max-age` | Authentication cookie max age in days | `30` |
| `-access-log` | Access log file path | |
| `-access-log-max-size` | Max log file size in MB before rotation | `100` |
| `-access-log-max-backups` | Max number of old log files to retain | `3` |
| `-access-log-max-age` | Max days to retain old log files | `28` |
| `-verbose`, `-v` | Enable debug logging to stderr | `false` |
| `-no-browser` | Do not open a browser; print the proxy URL and run the server in the foreground | `false` |
| `-configure` | Interactively create configuration file | |
| `-version` | Show version and exit | |

## Configuration File

Settings can be saved to a configuration file so you don't need to pass flags every time.

### Interactive Setup

```bash
markdown-proxy --configure
```

This walks you through each setting interactively and saves the result.

### File Location

| Platform | Path |
|----------|------|
| Linux | `~/.config/markdown-proxy/config.json` |
| macOS | `~/Library/Application Support/markdown-proxy/config.json` |
| Windows | `%APPDATA%/markdown-proxy/config.json` |

### Supported Settings

The configuration file stores these settings as JSON:

```json
{
  "plantuml-server": "https://www.plantuml.com/plantuml",
  "theme": "dark",
  "port": 9080,
  "listen": "127.0.0.1",
  "no-browser": false,
  "smb-hosts": ["fileserver", "nas.example.com"]
}
```

Command-line flags override configuration file values. Security-sensitive settings (`-auth-token`, `-access-log`, etc.) are not stored in the config file.

## Network Shares (Windows)

On Windows, files in a network share can be opened by their UNC path, without mapping a drive. This is off by default: allow the servers you use with `-smb-hosts fileserver,nas.example.com` or `smb-hosts` in the [configuration file](#supported-settings), and restart markdown-proxy.

Then enter `\\server\share\file.md` or `smb://server/share/file.md` on the top page or on the command line. The URL is `/smb/server/share/file.md`.

- **Only allow servers you know.** Windows may send your credentials to any server it connects to, even if the access fails. That is why a server that is not listed is never contacted. Use the full domain name if there is one
- Names must match as a whole (case is ignored). `nas` does not allow `nas.example.com`. Files of WSL can be opened with `wsl.localhost`
- Authentication is left to Windows. If a file cannot be opened, open the share in Explorer first and sign in there
- Links to `/smb/` on other sites (a wiki, for example) are blocked when clicked. Copy the URL into the address bar instead
- There is no live reload, and the list of shares of a server is not shown
- In HTML files, images with relative paths are not shown (Markdown files are not affected)
- Not available in remote mode. On Linux and macOS, mount the share and open it with `/local/`

## CSS Themes

markdown-proxy supports user-defined CSS themes in addition to the three built-in themes.

### Theme Directory

| Platform | Path |
|----------|------|
| Linux | `~/.config/markdown-proxy/themes/` |
| macOS | `~/Library/Application Support/markdown-proxy/themes/` |
| Windows | `%APPDATA%/markdown-proxy/themes/` |

On first launch, the three built-in themes are written here as editable CSS files:

- `github.css` — GitHub-style light theme
- `simple.css` — Serif light theme
- `dark.css` — Dark theme

### Adding a Custom Theme

1. Create a `.css` file in the themes directory, e.g. `~/.config/markdown-proxy/themes/mycolor.css`
2. Write standard CSS (no special scoping required — the file is loaded as the sole active stylesheet)
3. Restart markdown-proxy (or simply open a new page — the theme list is read at startup)
4. Select `mycolor` from the Theme dropdown

**Example:**

```css
body { font-family: "Source Serif Pro", serif; color: #1a1a1a; background: #fffff8; }
.toolbar { background: #f0ece0; border-color: #c8bfa0; }
.home-link, .toolbar-link { color: #8b4513; }
.markdown-body a { color: #8b4513; }
.markdown-body pre { background: #f5f0e8; border: 1px solid #c8bfa0; overflow: auto; }
.markdown-body pre code { background: none; padding: 0; font-size: 100%; }
.copy-btn { background: #fff; color: #444; border-color: #c8bfa0; }
.copy-btn:hover { background: #f0ece0; }
.copy-btn.copied { background: #d4edda; color: #155724; border-color: #c3e6cb; }
.toc-panel { background: #f5f0e8; border-left-color: #c8bfa0; }
.toc-header { border-bottom-color: #c8bfa0; }
.toc-list a.active { border-left-color: #8b4513; background: rgba(139,69,19,0.08); }
```

You can also edit the built-in themes directly — changes take effect on the next request (the file is read from disk on each theme CSS request).

## Operation Modes

### Local Mode (default)

```bash
markdown-proxy
```

The server binds to `127.0.0.1` and all features are available:
- Local file access (`/local/...`)
- Remote file access (`/http/...`, `/https/...`)
- Live reload via SSE (`/_sse`)
- Private network access is allowed for remote file fetching

### Remote Mode

```bash
markdown-proxy -listen 0.0.0.0 -auth-token my-secret-token
```

The server binds to the specified address for network access. For security:
- **Local file access is disabled**: `/local/` and `/_sse` return 403 Forbidden
- **Authentication is required**: `-auth-token` must be specified
- **Private network access is blocked**: SSRF protection prevents fetching from internal IPs
- **Top page** shows URL input only (no local file path input)

Users must authenticate via a login page (`/_login`) by entering the access token. The token is stored in an HttpOnly cookie for the configured duration.

## Access Logging

Access logs record each request in the following format:

```
2026-02-22T15:04:05+09:00 192.168.1.10 GET /https/github.com/user/repo 200 1234 150ms
```

- `-access-log /var/log/mdproxy/access.log`: Log to a file with automatic rotation
- In remote mode without `-access-log`: Logs to stdout by default
- In local mode without `-access-log`: No access logging

Log rotation is handled automatically using configurable size, count, and age limits.

## Live Reload

When viewing local Markdown files or directories (`/local/...`), the browser automatically reloads when the file or directory contents change. This uses Server-Sent Events (SSE) with filesystem notifications (fsnotify).

- **Local files only**: Remote files (`/http/...`, `/https/...`) are not affected
- **Local mode only**: Not available in remote mode
- **No configuration needed**: Works automatically for all local file views
- **Debounced**: Multiple rapid changes are coalesced into a single reload (100ms debounce)


## Printing Oversized Content

When a Markdown page is printed (the toolbar's Print link or the browser's print), and in the typeset mode, content that is larger than the page is fitted instead of being cut off. The screen view of the normal mode is not changed.

- **Images and Mermaid diagrams**: scaled down, keeping the aspect ratio, if they are wider or higher than the page's inner area (the paper minus its margins). Ones that fit are left alone, and nothing is scaled up
- **Tables**: scaled down (`zoom`) to the page's inner width if they are wider. There is no lower limit, so a very wide table can become small; print to PDF to zoom in
- **Code blocks**: wrapped (they scroll on screen, which a printed page cannot do)
- **Headings**: a heading is kept on the same page as what follows it. A figure right after a heading is scaled to leave room for the heading, so that both fit on one page (the typeset mode does the keeping itself, as Paged.js does not support `break-after: avoid`)

## Typeset Mode

The typeset mode shows a Markdown page laid out into pages, so that the page breaks can be checked on screen and are the ones printed. The layout is done by [Paged.js](https://pagedjs.org/), which is bundled with the binary (no CDN).

- **Switching**: the toolbar has a `Normal | Typeset` switch; the current mode is highlighted and the other side is a link. `Typeset` opens the page with `?mode=typeset`; `Normal` goes back. The mode is in the URL only: it is not saved, and following a link to another file opens that file in the normal mode
- **Targets**: Markdown files, local and remote. Text files, directory listings and other pages have no typeset mode
- **Paper and margins**: `@page` rules in the theme CSS. The default is `@page { size: A4; margin: 20mm; }`, placed before the theme so that a theme can override it. Rules in `@media print` also apply to the typeset view on screen, so a theme can keep a dark look in the normal mode and use a white page here, for example:

  ```css
  @page { size: A4; margin: 15mm; }
  @media print {
    .markdown-body { color: #000; }
  }
  ```

- **Print**: the toolbar's Print link prints the pages as shown (wait until "Typesetting..." has gone; Print waits for it itself)
- **Live reload**: off. When the file changes, a "need reload" notice appears; click it to reload and typeset again. The scroll position is kept per file in `sessionStorage` (this browser tab only) and restored after typesetting, so a reload or a theme switch returns to the same place
- **Not available**: Wide, TOC, and line anchor scrolling/highlighting. Theme switching reloads the page so that it is typeset again
- **Completion signal**: `<html data-typeset="done">` is set when typesetting has finished (`rendering` while it is running, `error` after a failure), and `data-typeset-pages` holds the page count. A script that drives the browser (to save a PDF, for example) can wait for it
- **Failure**: if typesetting fails (Paged.js cannot load, a stylesheet cannot be fetched, or it takes more than 120 seconds), the normal view is restored with a notice
- **Sample**: [`docs/samples/typeset-demo.css`](samples/typeset-demo.css) and [`docs/samples/typeset-demo.md`](samples/typeset-demo.md) show a framed page header (document name and number, written in the document itself), a footer with a logo, `Page n / N` and a CONFIDENTIAL notice, and a forced page break. To try it, copy the CSS file to the themes directory (see [CSS Themes](#css-themes)), open the Markdown file, click `Typeset` in the toolbar and choose `typeset-demo` in the Theme menu. The theme imports the built-in `github` theme for the body look, so keep that file in the themes directory
- **Security**: the typeset page's Content-Security-Policy allows `fetch` from the pinned CDN (`connect-src 'self' https://cdn.jsdelivr.net`), because Paged.js reads the KaTeX stylesheet that way. All other pages keep `connect-src 'self'`

## Math Rendering

Mathematical expressions are rendered using [KaTeX](https://katex.org/). Use standard LaTeX syntax:

- **Inline math**: `$E = mc^2$` renders inline within text
- **Display math**: `$$\int_0^\infty e^{-x} dx = 1$$` renders as a centered block

No configuration needed. Math expressions are automatically detected and rendered.
