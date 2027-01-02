---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2027-01-02T06:44:25.995Z"
x-argyros-observed-at: "2027-01-02T05:44:25.995Z"
x-argyros-expired-after: "2027-01-02T08:44:25.995Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "03d3dd0e7e70395068848dee16f99abaadc67878cf5143aeabd2346ffad6f6d8"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "5e74825647cd4bbe38cd578cb26ec28f4abd829287f03414086454fc69f10029"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "6d8b168ee46616b9c4fe8c397532bfb28254c6fc33711a8d49c1aed175a91866"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "f7c88e105c575fe15a55ea43c5c65ce61de68db58fadbd505e569721eadf51af"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2027-01-02T05:56:22.442365311Z | 2027-01-02T06:56:22.442365311Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2027-01-02T05:44:25.995Z. Fetched UTC: 2027-01-02T05:56:24.112353627Z. Reference-only from 2027-01-02T06:44:25.995Z; no immediate purchase advice from 2027-01-02T08:44:25.995Z. Evaluate against the reader's current clock.

Rows: 93; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1179998 | 24 | unknown | unknown | 2027-01-02T05:44:25.995Z | listed |
| 610511015 | Wrathful Ego | 3100000 | 17 | unknown | unknown | 2027-01-02T05:44:25.995Z | listed |
| 610511013 | Wrathful Mind | 2100000 | 51 | unknown | unknown | 2027-01-02T05:44:25.995Z | listed |
| 610511014 | Wrathful Will | 2899999 | 16 | unknown | unknown | 2027-01-02T05:44:25.995Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530014 | Spiritstone | thin\_listing\_risk | 2700 | 4 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 1198 | 2 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1100000 | 3 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 5998 | 4 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 240000 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 5090 | 3 |
| 610680043 | Coriolus | thin\_listing\_risk | 100 | 1 |
| 610680050 | Ohkra | thin\_listing\_risk | 4111 | 1 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 177760 | 4 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 170000 | 4 |
| 610710013 | Tanned Robust Balaur Leather | thin\_listing\_risk | 200000 | 1 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 18000 | 2 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
