package template

import (
	"fmt"
	"html/template"
)

type PageData struct {
	Title     string
	Content   template.HTML
	Theme     string
	Themes    []string
	WatchPath string
	SourceURL string
	Nonce     string // CSP script nonce (csp.Nonce)

	// TypesetAvailable shows the link to the typeset mode (Markdown pages).
	TypesetAvailable bool
	// Typeset renders the page for Paged.js (?mode=typeset).
	Typeset bool
}

type DirEntry struct {
	Name  string
	IsDir bool
	URL   string
}

type DirPageData struct {
	Title     string
	Path      string
	Entries   []DirEntry
	Theme     string
	Themes    []string
	WatchPath string
	Nonce     string
}

type ErrorPageData struct {
	Title   string
	Theme   string
	Themes  []string
	Status  int
	Message string
	Hints   []template.HTML
	Nonce   string
}

func RenderMarkdown(data *PageData) ([]byte, error) {
	return renderTemplate(markdownPageTpl, data)
}

func RenderDirectory(data *DirPageData) ([]byte, error) {
	return renderTemplate(dirPageTpl, data)
}

func RenderError(data *ErrorPageData) ([]byte, error) {
	return renderTemplate(errorPageTpl, data)
}

func renderTemplate(tplStr string, data interface{}) ([]byte, error) {
	tpl, err := template.New("page").Parse(tplStr)
	if err != nil {
		return nil, fmt.Errorf("template parse error: %w", err)
	}
	var buf []byte
	w := &byteWriter{buf: &buf}
	if err := tpl.Execute(w, data); err != nil {
		return nil, fmt.Errorf("template execute error: %w", err)
	}
	return buf, nil
}

type byteWriter struct {
	buf *[]byte
}

func (w *byteWriter) Write(p []byte) (int, error) {
	*w.buf = append(*w.buf, p...)
	return len(p), nil
}

var markdownPageTpl = markdownPageTplHead + markdownPageTplTail

const markdownPageTplHead = `<!DOCTYPE html>
<html lang="en"{{if .Typeset}} class="typeset" data-typeset="rendering"{{end}}>
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.Title}} - markdown-proxy</title>
<style>` + commonCSS + `</style>
<style>` + lineAnchorCSS + `</style>
<style>` + tocCSS + `</style>
<style>` + copyButtonCSS + `</style>
<style>` + wideCSS + `</style>
<style>` + fitWrapCSS + `</style>
{{if not .Typeset}}<style>` + fitPrintCSS + `</style>{{end}}
{{if .TypesetAvailable}}<style>` + modeSwitchCSS + `</style>{{end}}
{{if .Typeset}}<style>` + typesetDefaultPageCSS + `</style>{{end}}
<link id="theme-css" rel="stylesheet" href="/_theme/{{.Theme}}.css">
<script nonce="{{.Nonce}}">var MDPROXY_THEMES=[{{range $i,$t:=.Themes}}{{if $i}},{{end}}"{{$t}}"{{end}}];</script>
` + wideHeadJS + `
{{if .Typeset}}<style data-pagedjs-ignore>` + typesetCSS + `</style>
<script nonce="{{.Nonce}}">` + typesetHeadJS + `</script>
<script nonce="{{.Nonce}}" src="` + PagedJSPath + `"></script>
<script nonce="{{.Nonce}}">` + typesetLoadCheckJS + typesetFitHandlerJS + `</script>{{end}}
`

const markdownPageTplTail = `<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/katex@0.16.11/dist/katex.min.css" integrity="sha384-nB0miv6/jRmo5UMMR1wu3Gz6NLsoTkbqJghGIsx//Rlm+ZU03BU6SQNC66uf4l5+" crossorigin="anonymous">
<script nonce="{{.Nonce}}" defer src="https://cdn.jsdelivr.net/npm/katex@0.16.11/dist/katex.min.js" integrity="sha384-7zkQWkzuo3B5mTepMUcHkMB5jZaolc2xDwL6VFqjFALcbeS9Ggm/Yr2r3Dy4lfFg" crossorigin="anonymous"></script>
<script nonce="{{.Nonce}}" src="https://cdn.jsdelivr.net/npm/mermaid@10.9.8/dist/mermaid.min.js" integrity="sha384-N3QqR/7q+xm3BGX+CBbNI8AUmRRqcsDzToy+0z1NLDI0QmTKW8zvwLvqulJgk3dP" crossorigin="anonymous"></script>
</head>
<body class="theme-{{.Theme}}">
<div class="toolbar">
  <a href="/" class="home-link">markdown-proxy</a>
  <div class="toolbar-actions">
    {{if .SourceURL}}<a href="{{.SourceURL}}" target="_blank" rel="noopener" class="toolbar-link">Source</a>{{end}}
    <a href="#" class="toolbar-link print-link">Print</a>
    {{if .Typeset}}<span class="mode-switch" role="group" aria-label="View mode"><a href="#" class="mode-opt normal-link" title="Back to the normal view">Normal</a><span class="mode-opt current" aria-current="true">Typeset</span></span>{{else if .TypesetAvailable}}<span class="mode-switch" role="group" aria-label="View mode"><span class="mode-opt current" aria-current="true">Normal</span><a href="?mode=typeset" class="mode-opt typeset-link" title="Lay out the page for printing">Typeset</a></span>{{end}}
    <a href="#" class="toolbar-link wide-toggle" title="Remove the width limit of the body">Wide</a>
    <a href="#" class="toolbar-link toc-toggle">TOC</a>
    <div class="theme-switcher">
      <label>Theme:</label>
      <select>
        {{range .Themes}}<option value="{{.}}"{{if eq . $.Theme}} selected{{end}}>{{.}}</option>
        {{end}}
      </select>
    </div>
  </div>
</div>
<div class="markdown-body">
{{.Content}}
</div>
{{if .Typeset}}<div id="typeset-root"></div>
<div id="typeset-notice" class="typeset-notice" hidden></div>{{end}}
<aside id="toc-panel" class="toc-panel">
  <div class="toc-header">Table of Contents</div>
  <div class="toc-body"><ul class="toc-list"></ul></div>
</aside>
<script nonce="{{.Nonce}}">
mermaid.initialize({startOnLoad: false, theme: document.body.className.indexOf('dark') >= 0 ? 'dark' : 'default'});
document.querySelector('.print-link').addEventListener('click', function(e) { e.preventDefault(); printPage(); });
function printPage() {
  {{if .Typeset}}if (document.documentElement.dataset.typeset === 'rendering') { document.addEventListener('typeset-done', printPage, {once: true}); return; }
  {{end}}var orig = document.title;
  var name = orig.split(' - ')[0].replace(/\.(md|markdown)$/i, '');
  document.title = name;

  function doPrint() { window.print(); document.title = orig; }

  var links = document.querySelectorAll('link[rel="stylesheet"]');
  var unloaded = [];
  for (var i = 0; i < links.length; i++) {
    var l = links[i];
    try { if (!l.sheet) unloaded.push(l); } catch(e) {}
  }
  if (unloaded.length === 0) { doPrint(); return; }

  var done = false;
  var remaining = unloaded.length;
  function tick() { if (!done && --remaining <= 0) { done = true; doPrint(); } }
  setTimeout(function() { if (!done) { done = true; doPrint(); } }, 3000);
  unloaded.forEach(function(l) {
    try { if (l.sheet) { tick(); return; } } catch(e) { tick(); return; }
    l.addEventListener('load', tick, {once: true});
    l.addEventListener('error', tick, {once: true});
  });
}
function switchTheme(theme) {
  var classes = Array.prototype.slice.call(document.body.classList);
  var kept = classes.filter(function(c) { return c.indexOf('theme-') !== 0; });
  kept.push('theme-' + theme);
  document.body.className = kept.join(' ');
  localStorage.setItem('mdproxy_theme', theme);
  // In typeset mode Paged.js has taken the theme link out of <head>; the page is reloaded instead.
  var link = document.getElementById('theme-css');
  if (link) link.href = '/_theme/' + theme + '.css';
  mermaid.initialize({startOnLoad: false, theme: theme.indexOf('dark') >= 0 ? 'dark' : 'default'});
}
document.querySelector('.theme-switcher select').addEventListener('change', function() { switchTheme(this.value);{{if .Typeset}} location.reload();{{end}} });
(function() {
  var saved = localStorage.getItem('mdproxy_theme');
  if (saved && MDPROXY_THEMES.indexOf(saved) >= 0) {
    switchTheme(saved);
    var sel = document.querySelector('.theme-switcher select');
    if (sel) sel.value = saved;
  }
})();
</script>
<script nonce="{{.Nonce}}">
document.addEventListener('DOMContentLoaded', function() {
  {{if .Typeset}}var mermaidDone;
  try {
  mermaidDone = mermaid.run();
  {{else}}mermaid.run();
  {{end}}
  document.querySelectorAll('.math.inline').forEach(function(el) {
    var tex = el.textContent.replace(/^\\\(/, '').replace(/\\\)$/, '').trim();
    katex.render(tex, el, {displayMode: false, throwOnError: false});
  });
  document.querySelectorAll('.math.display').forEach(function(el) {
    var tex = el.textContent.replace(/^\\\[/, '').replace(/\\\]$/, '').trim();
    katex.render(tex, el, {displayMode: true, throwOnError: false});
  });
  {{if .Typeset}}} finally {
    Promise.resolve(mermaidDone).catch(function() {}).then(window.__typesetRenderedDone);
  }
  {{end}}});
</script>
` + lineAnchorJS + `
` + tocJS + `
` + wideJS + `
{{if .Typeset}}` + typesetJS + `{{else}}` + fitTablesJS + `{{end}}
` + copyButtonJS + `
{{if .WatchPath}}
<script nonce="{{.Nonce}}">
(function() {
  var es = new EventSource('/_sse?path=' + encodeURIComponent('{{.WatchPath}}'));
  es.onmessage = function(e) {
    if (e.data === 'reload') {
      {{if .Typeset}}mdproxyNotice('need reload: the file changed (click to reload)', function() { location.reload(); });{{else}}location.reload();{{end}}
    }
  };
})();
</script>
{{end}}
</body>
</html>`

const dirPageTpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.Title}} - markdown-proxy</title>
<style>` + commonCSS + `</style>
<link id="theme-css" rel="stylesheet" href="/_theme/{{.Theme}}.css">
<script nonce="{{.Nonce}}">var MDPROXY_THEMES=[{{range $i,$t:=.Themes}}{{if $i}},{{end}}"{{$t}}"{{end}}];</script>
</head>
<body class="theme-{{.Theme}}">
<div class="toolbar">
  <a href="/" class="home-link">markdown-proxy</a>
  <div class="theme-switcher">
    <label>Theme:</label>
    <select>
      {{range .Themes}}<option value="{{.}}"{{if eq . $.Theme}} selected{{end}}>{{.}}</option>
      {{end}}
    </select>
  </div>
</div>
<div class="markdown-body">
<h1>{{.Path}}</h1>
<table>
<thead><tr><th>Name</th><th>Type</th></tr></thead>
<tbody>
{{range .Entries}}
<tr>
  <td><a href="{{.URL}}">{{.Name}}</a></td>
  <td>{{if .IsDir}}Directory{{else}}File{{end}}</td>
</tr>
{{end}}
</tbody>
</table>
</div>
<script nonce="{{.Nonce}}">
function switchTheme(theme) {
  var classes = Array.prototype.slice.call(document.body.classList);
  var kept = classes.filter(function(c) { return c.indexOf('theme-') !== 0; });
  kept.push('theme-' + theme);
  document.body.className = kept.join(' ');
  document.getElementById('theme-css').href = '/_theme/' + theme + '.css';
  localStorage.setItem('mdproxy_theme', theme);
}
document.querySelector('.theme-switcher select').addEventListener('change', function() { switchTheme(this.value); });
(function() {
  var saved = localStorage.getItem('mdproxy_theme');
  if (saved && MDPROXY_THEMES.indexOf(saved) >= 0) {
    switchTheme(saved);
    var sel = document.querySelector('.theme-switcher select');
    if (sel) sel.value = saved;
  }
})();
</script>
{{if .WatchPath}}
<script nonce="{{.Nonce}}">
(function() {
  var es = new EventSource('/_sse?path=' + encodeURIComponent('{{.WatchPath}}'));
  es.onmessage = function(e) {
    if (e.data === 'reload') {
      location.reload();
    }
  };
})();
</script>
{{end}}
</body>
</html>`

const errorPageTpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.Title}} - markdown-proxy</title>
<style>` + commonCSS + `</style>
<link id="theme-css" rel="stylesheet" href="/_theme/{{.Theme}}.css">
<script nonce="{{.Nonce}}">var MDPROXY_THEMES=[{{range $i,$t:=.Themes}}{{if $i}},{{end}}"{{$t}}"{{end}}];</script>
</head>
<body class="theme-{{.Theme}}">
<div class="toolbar">
  <a href="/" class="home-link">markdown-proxy</a>
  <div class="theme-switcher">
    <label>Theme:</label>
    <select>
      {{range .Themes}}<option value="{{.}}"{{if eq . $.Theme}} selected{{end}}>{{.}}</option>
      {{end}}
    </select>
  </div>
</div>
<div class="markdown-body">
<h1>{{.Status}} — {{.Title}}</h1>
<p>{{.Message}}</p>
{{if .Hints}}
<h3>What you can try</h3>
<ul>
{{range .Hints}}<li>{{.}}</li>
{{end}}
</ul>
{{end}}
</div>
<script nonce="{{.Nonce}}">
function switchTheme(theme) {
  var classes = Array.prototype.slice.call(document.body.classList);
  var kept = classes.filter(function(c) { return c.indexOf('theme-') !== 0; });
  kept.push('theme-' + theme);
  document.body.className = kept.join(' ');
  document.getElementById('theme-css').href = '/_theme/' + theme + '.css';
  localStorage.setItem('mdproxy_theme', theme);
}
document.querySelector('.theme-switcher select').addEventListener('change', function() { switchTheme(this.value); });
(function() {
  var saved = localStorage.getItem('mdproxy_theme');
  if (saved && MDPROXY_THEMES.indexOf(saved) >= 0) {
    switchTheme(saved);
    var sel = document.querySelector('.theme-switcher select');
    if (sel) sel.value = saved;
  }
})();
</script>
</body>
</html>`
