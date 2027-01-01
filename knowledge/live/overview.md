---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2027-01-01T18:44:24.802Z"
x-argyros-observed-at: "2027-01-01T17:44:24.802Z"
x-argyros-expired-after: "2027-01-01T20:44:24.802Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "f8b0cf04b1523ec29671cb28e5d70f92b21376d545cd793e1cd414974d75340f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "24444c58440ad50ae62b7514f900a51ef561c244ddd17e94ceda1ddee8fe893e"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "33310fc63f056fe6e94be0ed872a114b99990be7a05472ceeca5c3fd08dd030a"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "5fac96628a19475c4720c64be7b21eac0f2a432a8437176e4a938da6510277ac"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2027-01-01T18:29:53.312877535Z | 2027-01-01T19:29:53.312877535Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2027-01-01T17:44:24.802Z. Fetched UTC: 2027-01-01T18:29:54.27818211Z. Reference-only from 2027-01-01T18:44:24.802Z; no immediate purchase advice from 2027-01-01T20:44:24.802Z. Evaluate against the reader's current clock.

Rows: 93; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 28 | unknown | unknown | 2027-01-01T17:44:24.802Z | listed |
| 610511015 | Wrathful Ego | 2700000 | 37 | unknown | unknown | 2027-01-01T17:44:24.802Z | listed |
| 610511013 | Wrathful Mind | 2139990 | 30 | unknown | unknown | 2027-01-01T17:44:24.802Z | listed |
| 610511014 | Wrathful Will | 2600000 | 23 | unknown | unknown | 2027-01-01T17:44:24.802Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530011 | Raw Leather | thin\_listing\_risk | 12998 | 4 |
| 610530014 | Spiritstone | thin\_listing\_risk | 2790 | 3 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 439 | 4 |
| 610650012 | Asvata Log | thin\_listing\_risk | 44800 | 1 |
| 610660028 | Fine Sapphire Gemstone | thin\_listing\_risk | 8000 | 4 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 8300 | 2 |
| 610680043 | Coriolus | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 2 |
| 610680050 | Ohkra | thin\_listing\_risk | 4900 | 3 |
| 610680053 | Conide | thin\_listing\_risk | 2800 | 1 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 177777 | 3 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 175000 | 4 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
