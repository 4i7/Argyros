---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T07:44:23.316Z"
x-argyros-observed-at: "2026-12-18T06:44:23.316Z"
x-argyros-expired-after: "2026-12-18T09:44:23.316Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "6da1bb820f8ac06afdf1d65d6ba5c426f90cf8a476688bcd52c3336a8334a37e"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "29fe2d864be5730340eb65b04c2931b1796c686e2e594820f2b4e7e2262abbe5"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "093745f699d87d489fcbe492f6bef1711bd7d2bdf54523fe495d1c0a09668ff7"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "ff48a684b56e2abe7d04af33911c756a16b4a0926c4685e17280d8ea1b595ffd"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T07:02:38.945233224Z | 2026-12-18T08:02:38.945233224Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T06:44:23.316Z. Fetched UTC: 2026-12-18T07:02:40.718157739Z. Reference-only from 2026-12-18T07:44:23.316Z; no immediate purchase advice from 2026-12-18T09:44:23.316Z. Evaluate against the reader's current clock.

Rows: 92; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 48 | 0 | 3599 | 2026-12-18T06:44:23.316Z | listed |
| 610511015 | Wrathful Ego | 3500000 | 44 | -12.5 | 3599 | 2026-12-18T06:44:23.316Z | listed |
| 610511013 | Wrathful Mind | 3218800 | 50 | 0.5875 | 3599 | 2026-12-18T06:44:23.316Z | listed |
| 610511014 | Wrathful Will | 3299995 | 52 | -0.00015151515151515152 | 3599 | 2026-12-18T06:44:23.316Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650012 | Asvata Log | ask\_rise\_watch | 7998 | 9 |
| 610610013 | Odyle | ask\_rise\_watch | 5499 | 143 |
| 610610014 | Fine Odyle | ask\_rise\_watch | 12500 | 32 |
| 610511015 | Wrathful Ego | ask\_drop\_watch | 3500000 | 44 |
| 610660032 | Pure Diamond Gemstone | ask\_drop\_watch | 110000 | 9 |
| 610660035 | Radiant Diamond Gemstone | ask\_rise\_watch | 994888 | 8 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 120000 | 3 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 7800 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 68000000 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 5200 | 2 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 3 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
