<div class="doc-header">
<span class="doc-number">No. DOC-2026-0042</span>
<span class="doc-name">Design Review Report</span>
</div>

# Design Review Report

This is a sample document for the typeset mode of markdown-proxy. Click `Typeset` in the toolbar and choose the theme `typeset-demo` (see [Appendix A](#appendix-a-how-this-sample-works)) to see a framed page header, a logo, page numbers and a confidentiality notice on every page.

| Item | Value |
|---|---|
| Document | Design Review Report |
| Document No. | DOC-2026-0042 |
| Version | 1.2 |
| Date | 2026-12-20 |
| Status | Approved for internal use |

## 1. Purpose

This report summarizes the review of the proposed log collection service. It records what was examined, what was decided, and what remains open, so that the decision can be traced later. The name and the number of this document, shown in the frame at the top of every printed page, are written once, at the beginning of the source.

## 2. Background

The current setup copies log files by hand from each host. This is slow, and it makes it hard to answer a simple question such as "what did host A report just before the outage?" The proposal replaces the manual copy with a collector on each host and a central store, with these goals:

- All logs of a host are available in one place within one minute.
- A query over the last 24 hours returns within a few seconds.
- A host that is offline for a while catches up without loss when it returns.
- Access to the store follows the existing permission model.

## 3. Architecture

Each host runs a small collector that tails the log files and sends batches to the ingest service. The ingest service validates and stores them. Readers use the query service.

```mermaid
graph LR
  A[Collector on host] -->|batches| B[Ingest service]
  B --> C[(Store)]
  D[Query service] --> C
  E[Reader] --> D
```

The collector keeps a local offset per file, so that after a restart it continues where it stopped. Batches carry a sequence number, and the ingest service drops duplicates. Together these two rules give at-least-once delivery without duplicates in the store.

### 3.1 Data model

A log record has the fields below. The `host` and `time` fields are used by every query, so the store is partitioned by them.

| Field | Type | Description |
|---|---|---|
| `host` | string | Name of the host that wrote the line |
| `time` | timestamp | Time of the line, in UTC |
| `source` | string | Path of the log file on the host |
| `seq` | integer | Sequence number of the batch the line came in |
| `line` | string | The log line, without the trailing newline |

### 3.2 Batching

A collector sends a batch when it holds 500 lines or when one second has passed, whichever comes first. The sketch below shows the rule.

```go
// flush sends the batch when it is full (500 lines) or when the timer fires.
func (c *Collector) add(l Line) {
	c.batch = append(c.batch, l)
	if len(c.batch) >= 500 {
		c.flush()
	}
}

func (c *Collector) flush() {
	if len(c.batch) == 0 {
		return
	}
	c.send(Batch{Seq: c.nextSeq(), Lines: c.batch})
	c.batch = nil
}
```

## 4. Capacity estimate

With $n$ hosts writing $r$ lines per second of $s$ bytes on average, the ingest rate is $R = n \cdot r \cdot s$. For the planned fleet the estimate is:

$$R = 400 \times 50 \times 220\ \text{bytes} \approx 4.4\ \text{MB/s}$$

Over a retention of 30 days this is about $4.4 \times 86400 \times 30 \approx 11.4$ TB before compression. The measured compression ratio on a sample of real logs was 8:1, so the store needs about 1.4 TB.

| Scenario | Hosts | Lines/s per host | Ingest rate | Store size (30 days) |
|---|---|---|---|---|
| Current | 400 | 50 | 4.4 MB/s | 1.4 TB |
| Growth (+50%) | 600 | 50 | 6.6 MB/s | 2.1 TB |
| Peak (x4 for 1 hour) | 400 | 200 | 17.6 MB/s | burst only |

## 5. Decisions

1. The collector is written in Go and runs as a single static binary with no runtime dependencies.
2. Delivery is at-least-once with de-duplication in the ingest service (see section 3).
3. The store is partitioned by `host` and day. Queries over the last 24 hours touch at most two partitions per host.
4. Access control reuses the existing groups; no new permission model is introduced.

## 6. Open issues

- [x] Confirm the compression ratio on real logs.
- [x] Decide the batch size and interval.
- [ ] Decide what happens when the store is full: stop ingesting, or drop the oldest partition.
- [ ] Check the load of the query service for the 24-hour range on the peak scenario.
- [ ] Define the retention for hosts that are removed from the fleet.

> **Note.** Items that are still open are not blockers for the first rollout, which is limited to 50 hosts. They must be closed before the rollout is widened.

## 7. Schedule

| Phase | Content | Period |
|---|---|---|
| 1 | Collector and ingest service on 5 hosts | Weeks 1-3 |
| 2 | Query service, access control | Weeks 4-6 |
| 3 | Rollout to 50 hosts | Weeks 7-8 |
| 4 | Review and widening of the rollout | Week 9 |

<div class="page-break"></div>

## Appendix A. How this sample works

The frame at the top of each page and the logo, page number and confidentiality notice at the bottom are not part of this document: they come from the theme `typeset-demo.css` (next to this file).

1. Copy `typeset-demo.css` to the themes directory (see "CSS Themes" in `docs/usage.md`).
2. Open this file, click `Typeset` in the toolbar and choose `typeset-demo` in the Theme menu.
3. Print as usual. The pages on screen are the pages that are printed.

The pieces are:

| What | How |
|---|---|
| Document name and number in a frame on every page | The `<div class="doc-header">` block at the top of this file. The theme gives it `position: running(docheader)`, which takes it out of the body and repeats it in the page header (`@top-center { content: element(docheader) }`). Edit the text in this file and every page follows. |
| Logo | `@bottom-left { content: url(...) }`. The sample embeds a small SVG as a data URI; replace it with your own image. |
| Page / total pages | `@bottom-center { content: "Page " counter(page) " / " counter(pages) }` |
| CONFIDENTIAL | `@bottom-right { content: "CONFIDENTIAL" }` |
| Paper and margins | `@page { size: A4; margin: ... }` |
| New page on demand | `<div class="page-break"></div>` (this appendix starts on a new page that way) |

In the normal mode the same file is shown without pages; the `doc-header` block is then an ordinary framed box at the top of the document.

## Appendix B. Changing the sample

- **Another document**: copy the `doc-header` block to the top of any Markdown file and change the two texts. The theme does the rest.
- **Another paper size**: change `size` in `@page` (for example `A4 landscape` or `Letter`).
- **No confidentiality notice**: delete the `@bottom-right` block, or change its `content`.
- **Different texts per page range**: Paged.js also supports named pages (`page: name` on an element and `@page name { ... }`), which can be used for a different first page or for landscape pages.
