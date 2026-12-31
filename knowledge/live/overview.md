---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-31T22:44:22.308Z"
x-argyros-observed-at: "2026-12-31T21:44:22.308Z"
x-argyros-expired-after: "2027-01-01T00:44:22.308Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c452432647ab669194f71e4d915201f8a50c4d50b5a1a06733896b00f18027e3"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "b02e04954639b31ef973ea563e5195a35b9541b9a4ac28edd65a16bcc3b81171"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "138325ab62062d1a4d4006b873edc71fde534d969b6882cba242b3e035929c69"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "fdf96a8317d762d10f9aed41f01a7d93bd8d4c80c2f6a51d13199ff30c97efdc"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-31T22:21:25.875720704Z | 2026-12-31T23:21:25.875720704Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-31T21:44:22.308Z. Fetched UTC: 2026-12-31T22:21:27.261185632Z. Reference-only from 2026-12-31T22:44:22.308Z; no immediate purchase advice from 2027-01-01T00:44:22.308Z. Evaluate against the reader's current clock.

Rows: 93; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 960000 | 31 | unknown | unknown | 2026-12-31T21:44:22.308Z | listed |
| 610511015 | Wrathful Ego | 3050000 | 28 | unknown | unknown | 2026-12-31T21:44:22.308Z | listed |
| 610511013 | Wrathful Mind | 2000000 | 30 | unknown | unknown | 2026-12-31T21:44:22.308Z | listed |
| 610511014 | Wrathful Will | 2950000 | 41 | unknown | unknown | 2026-12-31T21:44:22.308Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 649981 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 2788 | 4 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 5999 | 3 |
| 610650012 | Asvata Log | thin\_listing\_risk | 4444 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 181111 | 4 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 2800 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 179000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 950000 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 9800 | 2 |
| 610680043 | Coriolus | thin\_listing\_risk | 100 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 8800 | 4 |
| 610680053 | Conide | thin\_listing\_risk | 3980 | 2 |

Showing up to 12 of 23 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
