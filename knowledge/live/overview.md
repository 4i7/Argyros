---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-13T03:44:25.777Z"
x-argyros-observed-at: "2026-12-13T02:44:25.777Z"
x-argyros-expired-after: "2026-12-13T05:44:25.777Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "7113477e64e56238aa4f471ea14737be8e976eca9e3d20a5d5efb922a47ae04e"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "15506fd202ebb9a62a4ba21b712058bc68fe21cbcdd4e857b251f81cc2292194"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "17875854b78ec051673480dd607739b04d33302cb7b552129904eeff9a0b675b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "6e54fe2e69e528cba6880c180d79d21b7f1a86bd1680534aa0888fec03667985"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-13T03:02:17.081628872Z | 2026-12-13T04:02:17.081628872Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-13T02:44:25.777Z. Fetched UTC: 2026-12-13T03:02:18.254352351Z. Reference-only from 2026-12-13T03:44:25.777Z; no immediate purchase advice from 2026-12-13T05:44:25.777Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 910000 | 40 | unknown | unknown | 2026-12-13T02:44:25.777Z | listed |
| 610511015 | Wrathful Ego | 4749995 | 74 | unknown | unknown | 2026-12-13T02:44:25.777Z | listed |
| 610511013 | Wrathful Mind | 4000000 | 84 | unknown | unknown | 2026-12-13T02:44:25.777Z | listed |
| 610511014 | Wrathful Will | 3200000 | 50 | unknown | unknown | 2026-12-13T02:44:25.777Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 24000 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 4999 | 2 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 1299 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 11500 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 154998 | 2 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 1050000 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 10000154 | 1 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 10000155 | 1 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
