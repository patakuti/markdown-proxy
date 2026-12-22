package template

// Fitting oversized content when printing.
//
// Figures (img, Mermaid SVG) and tables that do not fit in the page are
// shrunk, keeping the aspect ratio, so that they are not cut off; code blocks
// are wrapped. Content that already fits is left alone. The screen view of the
// normal mode is not changed.
//
// Normal mode: in print, 100vw / 100vh are the width / height of the page's
// inner area (measured), so figures are fitted by CSS alone. Tables cannot be
// shrunk by CSS, so they are measured with the print layout (the change of
// matchMedia('print') fires with the print layout already applied) and shrunk
// with zoom.
//
// Typeset mode: Paged.js applies @media print rules on screen too, and vh is
// the height of the screen there, so the figure rules are not used. The inner
// size of the page is read when Paged.js lays out the first page and given to
// the figures as CSS variables (see typesetFitHandlerJS), and tables are
// shrunk before the content is laid out.

// fitWrapCSS wraps code blocks in print (also in typeset mode, which shows
// the pages as they are printed). The themes make <pre> a scroll container
// (overflow: auto), which Paged.js cannot split: a code block taller than the
// page was cut off. Wrapped code needs no scrolling, so it is made visible.
// !important: the theme CSS comes later.
const fitWrapCSS = `
@media print {
  .markdown-body pre { white-space: pre-wrap; overflow-wrap: anywhere; overflow: visible !important; }
}
`

// fitPrintCSS shrinks figures that are larger than the page in print.
// Normal mode only: see the comment above.
// The tooltip element of Mermaid (empty, at the end of <body>) can add a blank
// last page when it falls on a page boundary (measured in typeset mode).
const fitPrintCSS = `
@media print {
  .mermaidTooltip { display: none !important; }
  .markdown-body img { max-width: 100%; max-height: calc(100vh - var(--fit-reserve, 0px) - 2px); object-fit: contain; }
  .markdown-body pre.mermaid svg { max-height: calc(100vh - var(--fit-pad, 0px) - var(--fit-reserve, 0px) - 2px); vertical-align: top; }
}
`

// fitTypesetCSS is the typeset mode's counterpart of fitPrintCSS. The variables
// are set when the first page is laid out; until then nothing is limited.
const fitTypesetCSS = `
html.typeset .pagedjs_page img { max-width: var(--fit-w, 100%); max-height: calc(var(--fit-h, 100000px) - var(--fit-reserve, 0px) - 24px); object-fit: contain; }
html.typeset .pagedjs_page pre.mermaid svg { max-height: calc(var(--fit-h, 100000px) - var(--fit-pad, 0px) - var(--fit-reserve, 0px) - 24px); vertical-align: top; }
`

// A Mermaid diagram sits in a <pre> that has padding, a border and margins (the
// theme decides how much), so the SVG may be only as high as the page minus them:
// the script sets --fit-pad on each <pre class="mermaid"> (measured, so that
// every theme and custom theme works).

// Slack under the height limits, found by measurement: 2px in the normal mode.
// In the typeset mode Paged.js needs more: with 2px, pages came out blank or
// split, and 24px (about a line of text) gave the pages expected.
// (In the normal mode a 24px slack was once needed because the room for the
// figures was set after the print layout was applied, see fitFigures.)

// fitTablesJS shrinks the tables that are wider than the body in print.
// The change of matchMedia('print') fires after the print layout is applied
// (measured with Chrome), so the width of the body is the printed width.
// A table that overflows is as wide as its narrowest layout, so its width is
// the width it needs.
const fitTablesJS = `<script nonce="{{.Nonce}}">
(function() {
  function tables() { return document.querySelectorAll('.markdown-body table'); }
  // The room that figures must leave (for the heading before them, and for
  // the box of a Mermaid diagram) is set in beforeprint, while the page is
  // still laid out for the screen: the number of pages is fixed from the
  // print layout, and a value set later (when the print layout is already
  // applied) leaves blank pages at the end (measured in Chromium).
  function fitFigures() {
    Array.prototype.forEach.call(document.querySelectorAll('.markdown-body h1, .markdown-body h2, .markdown-body h3, .markdown-body h4, .markdown-body h5, .markdown-body h6'), function(h) {
      var next = h.nextElementSibling;
      if (!next) return;
      var c = getComputedStyle(h);
      next.style.setProperty('--fit-reserve', (h.offsetHeight + parseFloat(c.marginTop) + parseFloat(c.marginBottom)) + 'px');
    });
    Array.prototype.forEach.call(document.querySelectorAll('.markdown-body pre.mermaid'), function(m) {
      var c = getComputedStyle(m);
      var pad = parseFloat(c.paddingTop) + parseFloat(c.paddingBottom) + parseFloat(c.borderTopWidth) + parseFloat(c.borderBottomWidth) + parseFloat(c.marginTop) + parseFloat(c.marginBottom);
      m.style.setProperty('--fit-pad', pad + 'px');
    });
  }
  function fit() {
    var body = document.querySelector('.markdown-body');
    if (!body) return;
    var cs = getComputedStyle(body);
    var avail = body.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
    if (!(avail > 0)) return;
    Array.prototype.forEach.call(tables(), function(t) { t.style.zoom = ''; });
    Array.prototype.forEach.call(tables(), function(t) {
      var w = t.offsetWidth;
      if (w > avail + 1) t.style.zoom = String(avail / w);
    });
  }
  function reset() {
    Array.prototype.forEach.call(tables(), function(t) { t.style.zoom = ''; });
  }
  window.addEventListener('beforeprint', fitFigures);
  var mq = window.matchMedia && window.matchMedia('print');
  if (!mq || !mq.addEventListener) return;
  mq.addEventListener('change', function(e) { if (e.matches) fit(); else reset(); });
})();
</script>
`

// typesetFitHandlerJS runs right after the Paged.js script tag: a handler that,
// when the first page is about to be laid out, reads the inner size of the page,
// publishes it as --fit-w / --fit-h for the figures, and shrinks the tables that
// are wider than the page. The content is not laid out yet, so no page is
// affected by the change.
const typesetFitHandlerJS = `
(function() {
  if (!window.Paged || !window.Paged.Handler) return;
  var done = false;
  class FitHandler extends window.Paged.Handler {
    beforePageLayout(page, content, breakToken, chunker) {
      if (done) return;
      done = true;
      var w = page.area.clientWidth, h = page.area.clientHeight;
      if (!(w > 0 && h > 0)) return;
      document.documentElement.style.setProperty('--fit-w', w + 'px');
      document.documentElement.style.setProperty('--fit-h', h + 'px');
      var src = chunker && chunker.source;
      if (!src || !src.querySelectorAll) return;
      Array.prototype.forEach.call(src.querySelectorAll('table[data-fit-w]'), function(t) {
        var need = parseFloat(t.getAttribute('data-fit-w'));
        if (need > w + 1) t.style.zoom = String(w / need);
      });
    }
  }
  window.Paged.registerHandlers(FitHandler);
})();
`
