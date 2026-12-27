---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-27T19:44:24.893Z"
x-argyros-observed-at: "2026-12-27T18:44:24.893Z"
x-argyros-expired-after: "2026-12-27T21:44:24.893Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "ba9ce13cc9f38cdbe037e7ab54c72e8a4626d11899bdbab8e7a3689ebbf8a31f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "945774a1b14219e0b5750fc74d1b9b6a89551584d124760b654489ce8a0fe0fc"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "ea55a4a32cc5209d0c25ae00137eb1719251f11327bab0602c7cee2628b596a8"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "83096b297632b52597121363f3aa68e13d7747ddf64128b997743f0cd102f197"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-27T19:15:42.939147458Z | 2026-12-27T20:15:42.939147458Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-27T18:44:24.893Z. Fetched UTC: 2026-12-27T19:15:44.033764409Z. Reference-only from 2026-12-27T19:44:24.893Z; no immediate purchase advice from 2026-12-27T21:44:24.893Z. Evaluate against the reader's current clock.

Rows: 93; listed: 74; listed at this observation: 74; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 998888 | 9 | unknown | unknown | 2026-12-27T18:44:24.893Z | listed |
| 610511015 | Wrathful Ego | 3055555 | 5 | unknown | unknown | 2026-12-27T18:44:24.893Z | listed |
| 610511013 | Wrathful Mind | 2179995 | 17 | unknown | unknown | 2026-12-27T18:44:24.893Z | listed |
| 610511014 | Wrathful Will | 2530000 | 14 | unknown | unknown | 2026-12-27T18:44:24.893Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 554000 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 97999999 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1680 | 2 |
| 610650012 | Asvata Log | thin\_listing\_risk | 39800 | 1 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 9500 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1200000 | 1 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 4000 | 4 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 320000 | 3 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 210000 | 1 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 1 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 7000 | 3 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
