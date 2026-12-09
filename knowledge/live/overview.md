---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-09T03:44:21.936Z"
x-argyros-observed-at: "2026-12-09T02:44:21.936Z"
x-argyros-expired-after: "2026-12-09T05:44:21.936Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "3baf72ebced0424840a67677e7302c5b90dc0c65bb6c3043193c5f73883551ca"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "29bfdea7cfb734a7d687c92848fb18992c306b2daeebcb60adb035e2569e2d2b"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "9e5d328475f59c84effd4caf84cf8155c5908f9f0212a945093545b480e8d275"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "d41c3e80c617e5b0ee954308fe4e1f95afa4d0a62455ddaf9fc2f934ed24df7e"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-09T03:12:04.07701703Z | 2026-12-09T04:12:04.07701703Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-09T02:44:21.936Z. Fetched UTC: 2026-12-09T03:12:06.263168295Z. Reference-only from 2026-12-09T03:44:21.936Z; no immediate purchase advice from 2026-12-09T05:44:21.936Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 880000 | 64 | 0.00011363649276874178 | 3586 | 2026-12-09T02:44:21.936Z | listed |
| 610511015 | Wrathful Ego | 5100000 | 28 | 2.00002040000408 | 3586 | 2026-12-09T02:44:21.936Z | listed |
| 610511013 | Wrathful Mind | 4900000 | 8 | 0.9153433541582785 | 3586 | 2026-12-09T02:44:21.936Z | listed |
| 610511014 | Wrathful Will | 3249999 | 56 | -0.00003076923076923077 | 3586 | 2026-12-09T02:44:21.936Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650012 | Asvata Log | ask\_rise\_watch | 7266 | 25 |
| 516530001 | Amplify Stone (Unique) | ask\_drop\_watch | 149999 | 27 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 66000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 49999 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 32998 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 4888 | 4 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 5800 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 46999 | 1 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 49997 | 4 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 500 | 3 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 4300 | 3 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 3500 | 2 |

Showing up to 12 of 13 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
