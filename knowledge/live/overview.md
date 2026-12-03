---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-03T14:10:48.11Z"
x-argyros-observed-at: "2026-12-03T13:10:48.11Z"
x-argyros-expired-after: "2026-12-03T16:10:48.11Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "fc9691f02dbe7d4e9e6c401f78f2d27917c581f5f0a71cf53ff091425d74b255"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "39bc7c52da00b1b643b18e46bbc8822503bc9ba134761e1fca2b6465895428de"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "2ae7251f792444b05d2711e43db7d4b77749ec57b2745e5548f2cfd3fe123896"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "71b78a6df96a1494b5cbfa1586a72387850a5a9c243085cab5170822fdf84a77"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-03T13:26:33.70905947Z | 2026-12-03T14:26:33.70905947Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-03T13:10:48.11Z. Fetched UTC: 2026-12-03T13:26:36.440045394Z. Reference-only from 2026-12-03T14:10:48.11Z; no immediate purchase advice from 2026-12-03T16:10:48.11Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 780000 | 74 | 0 | 3597 | 2026-12-03T13:10:48.11Z | listed |
| 610511015 | Wrathful Ego | 4580000 | 73 | 2.7622400373354514 | 3597 | 2026-12-03T13:10:48.11Z | listed |
| 610511013 | Wrathful Mind | 4420000 | 48 | 1.6091954022988506 | 3597 | 2026-12-03T13:10:48.11Z | listed |
| 610511014 | Wrathful Will | 3444442 | 74 | -0.000058064523621228853 | 3597 | 2026-12-03T13:10:48.11Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 8000 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 2 |
| 610650015 | Pure Yggdrasil Log | thin\_listing\_risk | 500 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 350000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 800000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 150000 | 1 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670042 | Targena | thin\_listing\_risk | 100 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 2 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 12000 | 4 |
| 610680043 | Coriolus | thin\_listing\_risk | 5000 | 3 |

Showing up to 12 of 31 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
