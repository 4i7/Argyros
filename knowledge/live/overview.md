---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-24T02:44:22.939Z"
x-argyros-observed-at: "2026-12-24T01:44:22.939Z"
x-argyros-expired-after: "2026-12-24T04:44:22.939Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "0876ba4ea0ac14539f8f8a3fde5ea873d56fcfdf4d6fce0125ae080f13e606b2"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "11b74d8164b7d48cfa755df00535afeab09f29c7341a76a1b0ddadd304d65639"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "76c5c9ec4acc8f59df346be701fed80bbb780c611ed5c659d4cb7e9375dba7ad"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "409c845b31e2b26c2ce2f56f2a1f2d4519cdf9c129897e0548691c06f04747a4"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-24T02:33:02.257636724Z | 2026-12-24T03:33:02.257636724Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-24T01:44:22.939Z. Fetched UTC: 2026-12-24T02:33:03.294902289Z. Reference-only from 2026-12-24T02:44:22.939Z; no immediate purchase advice from 2026-12-24T04:44:22.939Z. Evaluate against the reader's current clock.

Rows: 93; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 29 | -1.098901098901099 | 3597 | 2026-12-24T01:44:22.939Z | listed |
| 610511015 | Wrathful Ego | 2999999 | 34 | -0.000033333333333333335 | 3597 | 2026-12-24T01:44:22.939Z | listed |
| 610511013 | Wrathful Mind | 2399990 | 72 | -4.0004 | 3597 | 2026-12-24T01:44:22.939Z | listed |
| 610511014 | Wrathful Will | 2700000 | 34 | 0 | 3597 | 2026-12-24T01:44:22.939Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | ask\_rise\_watch | 85000 | 7 |
| 610620014 | Fine Orichalcum Ore | ask\_rise\_watch | 7600 | 5 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 980000 | 5 |
| 610710001 | Orichalcum Ingot | ask\_drop\_watch | 9000 | 12 |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 55540 | 17 |
| 610680053 | Conide | thin\_listing\_risk | 4600 | 4 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 900000 | 1 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 98000000 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 2000 | 2 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 1 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5200 | 3 |

Showing up to 12 of 31 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
