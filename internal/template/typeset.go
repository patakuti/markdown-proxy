package template

// Typeset mode (?mode=typeset): the page is laid out into pages by Paged.js,
// so that page breaks can be checked on screen and printed as shown.
// The normal mode does not include any of this.

// typesetDefaultPageCSS is the default paper. It is placed before the theme
// CSS so that a theme can override it with its own @page rule. It must be a
// normal (not data-pagedjs-ignore) style: Paged.js reads @page from it.
const typesetDefaultPageCSS = `@page { size: A4; margin: 20mm; }`

// modeSwitchCSS styles the [Normal | Typeset] switch in the toolbar. It is used
// by both modes, so that the switch looks the same and only the highlighted
// side changes. It has no print rule: the whole toolbar is hidden for print, and
// Paged.js applies @media print rules on screen too.
const modeSwitchCSS = `
.mode-switch { display: inline-flex; border: 1px solid; border-radius: 6px; overflow: hidden; font-size: 13px; }
.mode-opt { padding: 1px 10px; text-decoration: none; }
a.mode-opt:hover { text-decoration: underline; }
.mode-opt.current { font-weight: bold; background: rgba(128, 128, 128, .28); }
`

// typesetCSS is placed in a <style data-pagedjs-ignore>: Paged.js leaves it
// alone. Paged.js applies @media print rules on screen too, so the toolbar,
// which is hidden for print, is shown again here with @media screen.
//
// .markdown-body is positioned so that absolutely positioned content (KaTeX's
// hidden MathML, for one) stays inside the Paged.js page column. Otherwise its
// containing block is outside the columns, and Chrome shrinks the whole
// printout when such content is left in an overflow column of an earlier page.
const typesetCSS = `
html.typeset .markdown-body { position: relative; max-width: none; margin: 0; padding: 0; }
html.typeset .wide-toggle, html.typeset .toc-toggle, html.typeset .toc-panel { display: none !important; }
@media screen {
  html.typeset .toolbar { display: flex !important; position: sticky; top: 0; z-index: 10; }
  html.typeset #typeset-root { background: #d4d4d4; }
  html.typeset .pagedjs_pages { display: flex; flex-direction: column; align-items: center; gap: 16px; padding: 16px 0; }
  html.typeset .pagedjs_page [id] { scroll-margin-top: 48px; }
  html.typeset .pagedjs_page { flex: none; background: var(--typeset-paper, #fff); box-shadow: 0 1px 6px rgba(0,0,0,.4); }
  html.typeset .mode-opt.current { background: #d97706; color: #fff; }
  .typeset-notice {
    position: fixed; top: 48px; right: 16px; z-index: 20; max-width: 360px;
    padding: 8px 14px; border-radius: 6px; font-size: 13px;
    background: #fff7e0; color: #5c3d00; border: 1px solid #d97706; box-shadow: 0 2px 8px rgba(0,0,0,.3);
  }
  .typeset-notice.clickable { cursor: pointer; }
}
@media print {
  .typeset-notice, .mermaidTooltip { display: none !important; }
}
` + fitTypesetCSS

// typesetHeadJS sets up PagedConfig before Paged.js is loaded.
//
// Paged.js runs automatically; its before hook waits until the page is ready
// to be measured (Mermaid / KaTeX rendered, theme CSS applied, fonts and
// images loaded) and hands it the content and the stylesheets. Only the
// article is paginated: the toolbar stays outside. When it is done the state
// is published as <html data-typeset="done"> (or "error").
// If anything fails, the normal view is restored.
const typesetHeadJS = `
(function() {
  var root = document.documentElement;
  var removedStyles = [];
  var source = null;
  var previewing = false;
  var scrollKey = 'mdproxy_typeset_scroll:' + location.pathname;
  var resolveRendered;
  window.__typesetRendered = new Promise(function(r) { resolveRendered = r; });
  window.__typesetRenderedDone = function() { resolveRendered(); };

  // The notice element is in the body; a message sent earlier waits for it.
  var pending = null;
  document.addEventListener('DOMContentLoaded', function() {
    if (pending) window.mdproxyNotice(pending[0], pending[1]);
  });
  window.mdproxyNotice = function(msg, onclick) {
    var el = document.getElementById('typeset-notice');
    if (!el) { pending = [msg, onclick]; return; }
    if (!msg) { el.hidden = true; return; }
    el.textContent = msg;
    el.hidden = false;
    el.className = 'typeset-notice' + (onclick ? ' clickable' : '');
    el.onclick = onclick || null;
  };

  function describe(e) {
    if (typeof ProgressEvent !== 'undefined' && e instanceof ProgressEvent) return 'a stylesheet could not be loaded';
    return String((e && e.message) || e);
  }

  function fail(reason) {
    if (root.dataset.typeset !== 'rendering') return;
    root.dataset.typeset = 'error';
    Array.prototype.forEach.call(document.querySelectorAll('style[data-pagedjs-inserted-styles]'), function(e) { e.remove(); });
    removedStyles.forEach(function(e) { document.head.appendChild(e); });
    var host = document.getElementById('typeset-root');
    if (host) host.textContent = '';
    if (source) source.style.display = '';
    root.classList.remove('typeset');
    window.mdproxyPaging = false;
    if (window.mdproxyScrollToHash) window.mdproxyScrollToHash();
    window.mdproxyNotice('Typeset failed (' + reason + '). Showing the normal view.');
    console.error('typeset failed:', reason);
  }

  // Same as Paged.js' own collection of stylesheets, but the elements are kept
  // so that fail() can put them back.
  function collectStyles() {
    // Only <head> children: Mermaid puts <style> elements inside its SVG.
    var sel = ":scope > link[rel='stylesheet']:not([data-pagedjs-ignore]):not([media~='screen']), " +
      ":scope > style:not([data-pagedjs-ignore]):not([data-pagedjs-inserted-styles]):not([media~='screen'])";
    return Array.prototype.map.call(document.head.querySelectorAll(sel), function(el) {
      removedStyles.push(el);
      el.remove();
      if (el.nodeName === 'STYLE') { var o = {}; o[location.href] = el.textContent; return o; }
      return el.href;
    });
  }

  // The theme saved in localStorage is applied by changing the link's href
  // after load; wait until the sheet of the current href is in place.
  function themeApplied() {
    var l = document.getElementById('theme-css');
    return new Promise(function(res) {
      function ok() { return l.sheet && l.sheet.href === l.href; }
      if (ok()) return res();
      l.addEventListener('load', function() { res(); }, {once: true});
      l.addEventListener('error', function() { res(); }, {once: true});
      setTimeout(res, 5000);
    });
  }

  function imagesLoaded(el) {
    return Promise.all(Array.prototype.map.call(el.querySelectorAll('img'), function(img) {
      if (img.complete) return null;
      return new Promise(function(res) {
        img.addEventListener('load', function() { res(); }, {once: true});
        img.addEventListener('error', function() { res(); }, {once: true});
        setTimeout(res, 10000);
      });
    }));
  }

  // Records the width each table needs (its narrowest layout) in data-fit-w,
  // while the source is still laid out on screen. The fit handler (fit.go)
  // uses it when the page size is known.
  function measureTables(root) {
    Array.prototype.forEach.call(root.querySelectorAll('table'), function(t) {
      t.style.width = 'min-content';
      var w = t.offsetWidth;
      t.style.width = '';
      if (w > 0) t.setAttribute('data-fit-w', String(w));
    });
    // The height of a heading, which the figure that follows it must leave room for
    // (a heading is kept on the same page as what follows it).
    Array.prototype.forEach.call(root.querySelectorAll('h1, h2, h3, h4, h5, h6'), function(h) {
      var next = h.nextElementSibling;
      if (!next) return;
      var c = getComputedStyle(h);
      var r = h.offsetHeight + parseFloat(c.marginTop) + parseFloat(c.marginBottom);
      next.style.setProperty('--fit-reserve', r + 'px');
    });
    // The padding, border and margins of the Mermaid box, which the SVG's height must leave room for.
    Array.prototype.forEach.call(root.querySelectorAll('pre.mermaid'), function(m) {
      var c = getComputedStyle(m);
      var pad = parseFloat(c.paddingTop) + parseFloat(c.paddingBottom) + parseFloat(c.borderTopWidth) + parseFloat(c.borderBottomWidth) + parseFloat(c.marginTop) + parseFloat(c.marginBottom);
      m.style.setProperty('--fit-pad', pad + 'px');
    });
  }

  // Paged.js does not implement break-after: avoid (it only handles
  // break-inside: avoid), so a heading at the bottom of a page stays there.
  // Each heading is wrapped together with the element that follows it in a
  // block that is not broken (Paged.js ignores that when the block is taller
  // than a page, and then the heading still stays with the start of the next
  // element). Headings are done from the last, so that a heading followed by
  // a heading is kept with the whole next block.
  function keepHeadingsWithNext(root) {
    var hs = Array.prototype.slice.call(root.querySelectorAll('h1, h2, h3, h4, h5, h6')).reverse();
    hs.forEach(function(h) {
      var next = h.nextElementSibling;
      if (!next) return;
      var wrap = document.createElement('div');
      wrap.className = 'keep-with-next';
      wrap.style.breakInside = 'avoid';
      next.style.breakInside = 'auto';
      h.parentNode.insertBefore(wrap, h);
      wrap.appendChild(h);
      wrap.appendChild(next);
    });
  }

  async function before() {
    try {
      window.mdproxyNotice('Typesetting...');
      await window.__typesetRendered;
      await themeApplied();
      source = document.querySelector('.markdown-body');
      await imagesLoaded(source);
      if (document.fonts && document.fonts.ready) await document.fonts.ready;
      measureTables(source);
      var frag = document.createDocumentFragment();
      frag.appendChild(source.cloneNode(true));
      keepHeadingsWithNext(frag);
      source.style.display = 'none';
      window.PagedConfig.content = frag;
      window.PagedConfig.renderTo = document.getElementById('typeset-root');
      window.PagedConfig.stylesheets = collectStyles();
      previewing = true;
    } catch (e) {
      fail(describe(e));
      throw e;
    }
  }

  function after() {
    if (root.dataset.typeset !== 'rendering') return;
    var bg = getComputedStyle(document.body).backgroundColor;
    if (!bg || bg === 'rgba(0, 0, 0, 0)') bg = '#fff';
    root.style.setProperty('--typeset-paper', bg);
    if (source && source.parentNode) source.parentNode.removeChild(source);
    root.dataset.typesetPages = String(document.querySelectorAll('.pagedjs_page').length);
    root.dataset.typeset = 'done';
    window.mdproxyPaging = 'done';
    window.mdproxyNotice('');
    restoreScroll();
    document.dispatchEvent(new Event('typeset-done'));
  }

  // The browser cannot restore the scroll position of a page that is built
  // after load, so it is kept per file in sessionStorage (this tab only).
  // The page size is fixed, so the same offset is the same place in the
  // document after a reload (unless the file changed in between).
  // A URL with a fragment (#L12, #heading) goes to it instead, except when
  // coming back to the page (reload, back / forward).
  function restoreScroll() {
    var y = 0;
    try { y = parseInt(sessionStorage.getItem(scrollKey), 10) || 0; } catch (e) {}
    var nav = performance.getEntriesByType('navigation')[0];
    var returning = !!nav && (nav.type === 'reload' || nav.type === 'back_forward');
    var timer = null;
    window.addEventListener('scroll', function() {
      clearTimeout(timer);
      timer = setTimeout(function() {
        try { sessionStorage.setItem(scrollKey, String(Math.round(window.scrollY))); } catch (e) {}
      }, 150);
    }, {passive: true});
    if (y > 0 && (returning || !location.hash)) window.scrollTo(0, y);
    else if (window.mdproxyScrollToHash) window.mdproxyScrollToHash();
  }

  window.__typesetFail = fail;
  window.mdproxyPaging = 'building';
  window.PagedConfig = {auto: true, before: before, after: after};
  window.addEventListener('unhandledrejection', function(e) { if (previewing) fail(describe(e.reason)); });
  setTimeout(function() { fail('timeout'); }, 120000);
})();
`

// typesetJS runs after the page body: the link back to the normal view.
// typesetLoadCheckJS runs right after the Paged.js script tag.
const typesetLoadCheckJS = `if (!window.PagedPolyfill && window.__typesetFail) window.__typesetFail('Paged.js did not load');`

const typesetJS = `<script nonce="{{.Nonce}}">
(function() {
  var link = document.querySelector('.normal-link');
  if (link) link.href = location.pathname;
})();
</script>
`
