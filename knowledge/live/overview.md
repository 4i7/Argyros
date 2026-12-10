---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-10T18:44:26.958Z"
x-argyros-observed-at: "2026-12-10T17:44:26.958Z"
x-argyros-expired-after: "2026-12-10T20:44:26.958Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "62da7d3c043a1fccf7682c7c68a39effaa717d805a21bd5243f23c3f6a396da9"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "d0caba71147b8e5d9862c840186e72b7dba7bca2e65ddf51151439665e08e693"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "d4dd1b5a595ccbcb2aaf0af0b7d539969424adcb279e42c36704eb9313e32179"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "545ae6036e24703d19238396e18c7c63843a3a6922b14b433d2cf36b4e529b2b"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-10T18:02:28.088005944Z | 2026-12-10T19:02:28.088005944Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-10T17:44:26.958Z. Fetched UTC: 2026-12-10T18:02:29.429073635Z. Reference-only from 2026-12-10T18:44:26.958Z; no immediate purchase advice from 2026-12-10T20:44:26.958Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 850000 | 11 | unknown | unknown | 2026-12-10T17:44:26.958Z | listed |
| 610511015 | Wrathful Ego | 4999999 | 31 | unknown | unknown | 2026-12-10T17:44:26.958Z | listed |
| 610511013 | Wrathful Mind | 4470000 | 68 | unknown | unknown | 2026-12-10T17:44:26.958Z | listed |
| 610511014 | Wrathful Will | 3988870 | 33 | unknown | unknown | 2026-12-10T17:44:26.958Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 411111 | 3 |
| 610530011 | Raw Leather | thin\_listing\_risk | 8888 | 1 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 2650 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 155000 | 4 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 145000 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 150000 | 3 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 3900 | 1 |
| 610680050 | Ohkra | thin\_listing\_risk | 4100 | 3 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 9500 | 1 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
