package template

const lineAnchorJS = `<script nonce="{{.Nonce}}">
(function() {
  // Scrolls to the line of #L12 (or the nearest anchor before it). Other
  // fragments are left to the browser, unless the content is rebuilt after the
  // load (window.mdproxyPaging): nothing is scrolled while it is 'building', and
  // whoever builds it calls this when it is 'done'.
  function scrollToHash() {
    var paging = window.mdproxyPaging;
    if (paging === 'building') return;
    var m = location.hash.match(/^#L(\d+)(?:-L(\d+))?$/);
    if (!m) {
      if (paging !== 'done' || !location.hash) return;
      var id = location.hash.slice(1);
      try { id = decodeURIComponent(id); } catch (e) {}
      var target = document.getElementById(id);
      if (target) target.scrollIntoView();
      return;
    }
    var start = parseInt(m[1], 10);
    var end = m[2] ? parseInt(m[2], 10) : start;
    var el = null;
    for (var i = start; i <= end && !el; i++) el = document.getElementById('L' + i);
    for (var i = start - 1; i >= 1 && !el; i--) el = document.getElementById('L' + i);
    if (el) el.scrollIntoView({behavior: 'smooth', block: 'center'});
  }
  window.mdproxyScrollToHash = scrollToHash;

  function highlightLines() {
    // Clear previous highlights
    document.querySelectorAll('.line-highlight').forEach(function(el) {
      el.classList.remove('line-highlight');
    });

    scrollToHash();

    var hash = location.hash;
    if (!hash) return;

    // Parse #L12 or #L12-L34
    var m = hash.match(/^#L(\d+)(?:-L(\d+))?$/);
    if (!m) return;

    var startLine = parseInt(m[1], 10);
    var endLine = m[2] ? parseInt(m[2], 10) : startLine;

    // Find all line anchor elements in range
    var anchors = [];
    for (var i = startLine; i <= endLine; i++) {
      var el = document.getElementById('L' + i);
      if (el) anchors.push(el);
    }
    // Highlight: for source-line spans (text files), highlight the element directly;
    // for markdown anchors, highlight the parent block element.
    var highlighted = new Set();
    anchors.forEach(function(anchor) {
      var target;
      // The anchor of a block that follows a heading sits in the heading, but
      // the line is not the heading's: nothing to highlight, as for any block.
      if (anchor.classList.contains('line-anchor-after-heading')) return;
      if (anchor.classList.contains('source-line')) {
        target = anchor;
      } else {
        target = anchor.parentElement;
        while (target && target.classList.contains('markdown-body')) {
          target = null;
          break;
        }
      }
      if (target && !highlighted.has(target)) {
        highlighted.add(target);
        target.classList.add('line-highlight');
      }
    });
  }

  // Run on page load and hash change
  window.addEventListener('hashchange', highlightLines);
  window.addEventListener('DOMContentLoaded', highlightLines);
})();
</script>`

const lineAnchorCSS = `
.line-highlight {
  border-left-width: 3px;
  border-left-style: solid;
  transition: background-color 0.3s ease;
}
@media print {
  .line-highlight {
    background-color: transparent !important;
    border-left: none !important;
  }
}
`
