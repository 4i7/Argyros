---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2027-01-01T03:44:24.683Z"
x-argyros-observed-at: "2027-01-01T02:44:24.683Z"
x-argyros-expired-after: "2027-01-01T05:44:24.683Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "1b060daab46e3b893337a40544d679e0032d1a65dd4333d1839db81585721aa9"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "6adb214340d1d18fb497eee5dd1f2cfb52652987aedf57e7fa95b753e8409675"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "8e07e68fd71ccc617daf5db2b89bc7c392071099e24e20a207bda041ac7341c5"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "eec990b6616aa7a9704f69580d2f75256a6ada0f76cf13067d0ae3b7bf3fe7a0"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2027-01-01T02:56:27.698517384Z | 2027-01-01T03:56:27.698517384Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2027-01-01T02:44:24.683Z. Fetched UTC: 2027-01-01T02:56:29.019385249Z. Reference-only from 2027-01-01T03:44:24.683Z; no immediate purchase advice from 2027-01-01T05:44:24.683Z. Evaluate against the reader's current clock.

Rows: 93; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 28 | unknown | unknown | 2027-01-01T02:44:24.683Z | listed |
| 610511015 | Wrathful Ego | 2950000 | 17 | unknown | unknown | 2027-01-01T02:44:24.683Z | listed |
| 610511013 | Wrathful Mind | 2100000 | 35 | unknown | unknown | 2027-01-01T02:44:24.683Z | listed |
| 610511014 | Wrathful Will | 2966665 | 41 | unknown | unknown | 2027-01-01T02:44:24.683Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530014 | Spiritstone | thin\_listing\_risk | 776 | 4 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 5900 | 4 |
| 610660028 | Fine Sapphire Gemstone | thin\_listing\_risk | 7786 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 13600 | 2 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 179000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 940000 | 2 |
| 610670044 | Calendula | thin\_listing\_risk | 3500 | 2 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 9800 | 2 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 8500 | 1 |
| 610680043 | Coriolus | thin\_listing\_risk | 100 | 1 |
| 610680053 | Conide | thin\_listing\_risk | 3980 | 1 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 8000 | 4 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
