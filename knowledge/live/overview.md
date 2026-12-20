---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T22:44:24.423Z"
x-argyros-observed-at: "2026-12-20T21:44:24.423Z"
x-argyros-expired-after: "2026-12-21T00:44:24.423Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "661aa26ef28329e6cabeaa53665be6926b015a2f00d621946762f34f17c87f53"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "0b0ab992fbe5ba679cf4fb7f57b600ea430e34307d25e50b0313082348b001c3"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c89a9c14e7e540507a6d26e897e5c84556a3203b1328e915aad213e47c9d9979"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "c3742b43ea55ada54b9d02fa34f9e98ce9e38b8361d7b3e3304739298b93cc54"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T22:04:22.864041345Z | 2026-12-20T23:04:22.864041345Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T21:44:24.423Z. Fetched UTC: 2026-12-20T22:04:23.762555983Z. Reference-only from 2026-12-20T22:44:24.423Z; no immediate purchase advice from 2026-12-21T00:44:24.423Z. Evaluate against the reader's current clock.

Rows: 92; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 898000 | 69 | -0.2222222222222222 | 3599 | 2026-12-20T21:44:24.423Z | listed |
| 610511015 | Wrathful Ego | 3299989 | 47 | -5.7146 | 3599 | 2026-12-20T21:44:24.423Z | listed |
| 610511013 | Wrathful Mind | 2900000 | 38 | 0 | 3599 | 2026-12-20T21:44:24.423Z | listed |
| 610511014 | Wrathful Will | 3149966 | 30 | 0 | 3599 | 2026-12-20T21:44:24.423Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 57998 | 24 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 190000 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 15500 | 2 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 9000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 22222 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 17000 | 1 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 10000 | 1 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 110000 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 500 | 2 |

Showing up to 12 of 13 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
