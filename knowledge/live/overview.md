---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-29T19:44:23.969Z"
x-argyros-observed-at: "2026-12-29T18:44:23.969Z"
x-argyros-expired-after: "2026-12-29T21:44:23.969Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2ed539df8f561b1a8f5b1cf50ec30afaa175fd71f5b8fa85ba9ab1be956e9d37"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "6a9cc6103c8a301a05913a6a147fd6cd91247f4c7eed014c4c2cec13690d3ee2"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "f9435444f658dc64e44c9ae544251df9038be43f587089caea25f8c995ea4fec"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "b7a972af400c0a7a692cc23cf850573f839888a13cf05fe6f7494bb449b6f695"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-29T19:05:04.870703939Z | 2026-12-29T20:05:04.870703939Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-29T18:44:23.969Z. Fetched UTC: 2026-12-29T19:05:06.399762701Z. Reference-only from 2026-12-29T19:44:23.969Z; no immediate purchase advice from 2026-12-29T21:44:23.969Z. Evaluate against the reader's current clock.

Rows: 93; listed: 73; listed at this observation: 73; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 980000 | 32 | unknown | unknown | 2026-12-29T18:44:23.969Z | listed |
| 610511015 | Wrathful Ego | 3499998 | 14 | unknown | unknown | 2026-12-29T18:44:23.969Z | listed |
| 610511013 | Wrathful Mind | 2850000 | 14 | unknown | unknown | 2026-12-29T18:44:23.969Z | listed |
| 610511014 | Wrathful Will | 2750000 | 7 | unknown | unknown | 2026-12-29T18:44:23.969Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 899999 | 4 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 65000000 | 2 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 950000 | 3 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 248998 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 4200 | 2 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 47990 | 2 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 150000 | 1 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 12000 | 3 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 69999 | 4 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
