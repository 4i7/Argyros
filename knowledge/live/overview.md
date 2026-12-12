---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-12T16:44:21.354Z"
x-argyros-observed-at: "2026-12-12T15:44:21.354Z"
x-argyros-expired-after: "2026-12-12T18:44:21.354Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2b519d7830de606b409ce89186155a2f6f50f3f3746c67dcff14829b80ec623b"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "aa7afdefacc7719e7df98bec59a679c2f37e259887c3aa58573fede99c4d959b"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "18434f2bdcbab5f526e361490a4c7ece27bac2712e97307a24158371c1dd82b6"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "63fbb02089ba6f1c220eb7446341b2ae92054498b8195d00017b5f206d7e5e5f"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-12T16:02:31.851282075Z | 2026-12-12T17:02:31.851282075Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-12T15:44:21.354Z. Fetched UTC: 2026-12-12T16:02:33.517400768Z. Reference-only from 2026-12-12T16:44:21.354Z; no immediate purchase advice from 2026-12-12T18:44:21.354Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 38 | -2.173806710659468 | 3595 | 2026-12-12T15:44:21.354Z | listed |
| 610511015 | Wrathful Ego | 4478998 | 72 | 0.6516404494382022 | 3595 | 2026-12-12T15:44:21.354Z | listed |
| 610511013 | Wrathful Mind | 3988887 | 92 | -1.508962962962963 | 3595 | 2026-12-12T15:44:21.354Z | listed |
| 610511014 | Wrathful Will | 3248989 | 92 | 0 | 3595 | 2026-12-12T15:44:21.354Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530001 | Refining Stone | ask\_drop\_watch | 1000 | 22 |
| 610530008 | Artisan's Refining Stone | ask\_drop\_watch | 244444 | 40 |
| 610650016 | Pure Asvata Log | ask\_rise\_watch | 178887 | 11 |
| 602460005 | Sealed Kromede Wings | ask\_drop\_watch | 304990 | 19 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 145000 | 8 |
| 610670044 | Calendula | ask\_drop\_watch | 4255 | 15 |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_drop\_watch | 650000 | 24 |
| 600590001 | Balaur's Essence | ask\_drop\_watch | 14000 | 13 |
| 610620013 | Orichalcum Ore | ask\_rise\_watch | 2222 | 5 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 7777 | 3 |
| 610670043 | Azpha | thin\_listing\_risk | 5900 | 2 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 32998 | 1 |

Showing up to 12 of 23 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
