---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T17:44:25.807Z"
x-argyros-observed-at: "2026-12-19T16:44:25.807Z"
x-argyros-expired-after: "2026-12-19T19:44:25.807Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "29650601d9a501186a9451e02b7f3ae12e68a449321b51843d7b66bec0de171d"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a0c2061b9cfc48385e0ded0c9549d266e8b3cc1fb481899534e9aacdde68319d"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "4a41cd52b8b396ede59fa7f5a0bc0265c9a61265f0b1a7309a5037d95846eae2"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "aaced1bfbc193cdea664056bdebe5950248d9f5b172e03848285fb8c44bbe844"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T17:02:29.42616041Z | 2026-12-19T18:02:29.42616041Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T16:44:25.807Z. Fetched UTC: 2026-12-19T17:02:31.140008806Z. Reference-only from 2026-12-19T17:44:25.807Z; no immediate purchase advice from 2026-12-19T19:44:25.807Z. Evaluate against the reader's current clock.

Rows: 92; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 18 | unknown | unknown | 2026-12-19T16:44:25.807Z | listed |
| 610511015 | Wrathful Ego | 3699999 | 62 | unknown | unknown | 2026-12-19T16:44:25.807Z | listed |
| 610511013 | Wrathful Mind | 2887777 | 53 | unknown | unknown | 2026-12-19T16:44:25.807Z | listed |
| 610511014 | Wrathful Will | 3499998 | 7 | unknown | unknown | 2026-12-19T16:44:25.807Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 679999 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49000000 | 2 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 1397 | 3 |
| 610650012 | Asvata Log | thin\_listing\_risk | 20000 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 210000 | 3 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1400000 | 1 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 4545 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 140000 | 4 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 9999 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 3100 | 2 |
| 610680050 | Ohkra | thin\_listing\_risk | 3780 | 1 |

Showing up to 12 of 23 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
