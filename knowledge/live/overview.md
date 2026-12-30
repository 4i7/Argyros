---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-30T21:44:23.169Z"
x-argyros-observed-at: "2026-12-30T20:44:23.169Z"
x-argyros-expired-after: "2026-12-30T23:44:23.169Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "79294164577d384be5bcf3cbfee641dba76b6a6240b3881e0d9e64379d2801ea"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "6c0a4117cf8154f484b2008b3c38324da06b754837d85a5e2a720b1b250b876c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1e88e6848f8d39ff058f18c20e0eda9642eaa1557d22f260add7aa2a201d0a82"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "639a369a8285bc0eeb50557209e7c1668b282c071f4c2510581f35d36992f454"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-30T21:29:53.551542742Z | 2026-12-30T22:29:53.551542742Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-30T20:44:23.169Z. Fetched UTC: 2026-12-30T21:29:54.916290196Z. Reference-only from 2026-12-30T21:44:23.169Z; no immediate purchase advice from 2026-12-30T23:44:23.169Z. Evaluate against the reader's current clock.

Rows: 93; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 910000 | 25 | 0.5524861878453039 | 3597 | 2026-12-30T20:44:23.169Z | listed |
| 610511015 | Wrathful Ego | 3499998 | 3 | 6.707288630270924 | 3597 | 2026-12-30T20:44:23.169Z | listed |
| 610511013 | Wrathful Mind | 2880000 | 9 | 10.769273372797452 | 3597 | 2026-12-30T20:44:23.169Z | listed |
| 610511014 | Wrathful Will | 3000000 | 9 | 0.00003333334444444815 | 3597 | 2026-12-30T20:44:23.169Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460002 | Sealed Blue Wave Wings | ask\_rise\_watch | 680000 | 8 |
| 610511013 | Wrathful Mind | ask\_rise\_watch | 2880000 | 9 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 649981 | 1 |
| 610511015 | Wrathful Ego | thin\_listing\_risk | 3499998 | 3 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 4000 | 3 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 999999 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 60000000 | 4 |
| 610530001 | Refining Stone | thin\_listing\_risk | 1199 | 1 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 749 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 8200 | 3 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 8400 | 1 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
