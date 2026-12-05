---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-05T04:10:52.963Z"
x-argyros-observed-at: "2026-12-05T03:10:52.963Z"
x-argyros-expired-after: "2026-12-05T06:10:52.963Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "565944db51119bbe1941bc1a37366834e69c9faca73761a7aad743d8841a3438"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "e9880ff88397394992e9467db65a0ecc64dba6410e0fb0ab85934b47cbb403bd"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1d984400b15071d7b3c98c19252bf0141768d291e8e02397f24f09fecb11c81f"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "d4f2b2fcf9419a8a16e3d3c133305ceb76fdb6680472ad424e407b95b084e1a7"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-05T03:53:09.308361759Z | 2026-12-05T04:53:09.308361759Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T03:10:52.963Z. Fetched UTC: 2026-12-05T03:53:11.439774329Z. Reference-only from 2026-12-05T04:10:52.963Z; no immediate purchase advice from 2026-12-05T06:10:52.963Z. Evaluate against the reader's current clock.

Rows: 87; listed: 72; listed at this observation: 72; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 37 | unknown | unknown | 2026-12-05T03:10:52.963Z | listed |
| 610511015 | Wrathful Ego | 4977777 | 18 | unknown | unknown | 2026-12-05T03:10:52.963Z | listed |
| 610511013 | Wrathful Mind | 4199990 | 66 | unknown | unknown | 2026-12-05T03:10:52.963Z | listed |
| 610511014 | Wrathful Will | 3777776 | 39 | unknown | unknown | 2026-12-05T03:10:52.963Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530014 | Spiritstone | thin\_listing\_risk | 770 | 2 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 2299 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650015 | Pure Yggdrasil Log | thin\_listing\_risk | 500 | 2 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5500 | 3 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 10000251 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 13000 | 3 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 13900 | 1 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680049 | Morfa | thin\_listing\_risk | 3500 | 4 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
