---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-22T11:44:22.592Z"
x-argyros-observed-at: "2026-12-22T10:44:22.592Z"
x-argyros-expired-after: "2026-12-22T13:44:22.592Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "01b22c10c6d4ac7a66df795eecb3cfbf5041a687dea1f4920fed9004b1c75fbf"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "e559df207c496897a1763ffafa680bcf9b649548145af6f11ba50f973b63e363"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "82f8b45986ea03b66bf88e08e457f6a55049be1a4a30edb4026430bb36c85257"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "320243defd8931097af04bd7a5d315e04dc1675d0c48afd935b1e399844e1567"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-22T11:02:37.63781599Z | 2026-12-22T12:02:37.63781599Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-22T10:44:22.592Z. Fetched UTC: 2026-12-22T11:02:38.753980461Z. Reference-only from 2026-12-22T11:44:22.592Z; no immediate purchase advice from 2026-12-22T13:44:22.592Z. Evaluate against the reader's current clock.

Rows: 93; listed: 75; listed at this observation: 75; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 820000 | 89 | -2.3797902355980427 | 3598 | 2026-12-22T10:44:22.592Z | listed |
| 610511015 | Wrathful Ego | 3299999 | 43 | -0.000030303030303030302 | 3598 | 2026-12-22T10:44:22.592Z | listed |
| 610511013 | Wrathful Mind | 2722999 | 26 | 0 | 3598 | 2026-12-22T10:44:22.592Z | listed |
| 610511014 | Wrathful Will | 3100000 | 24 | -3.1249394530871584 | 3598 | 2026-12-22T10:44:22.592Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650012 | Asvata Log | ask\_rise\_watch | 8000 | 7 |
| 610620014 | Fine Orichalcum Ore | ask\_drop\_watch | 5888 | 36 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 800000 | 22 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 71500000 | 1 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2495 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 16000 | 3 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
