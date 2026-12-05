---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-05T01:10:51.867Z"
x-argyros-observed-at: "2026-12-05T00:10:51.867Z"
x-argyros-expired-after: "2026-12-05T03:10:51.867Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "08f98069a7329587facaf0c731f36e8414ae6b9cd044e6c62deb06847284baca"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "23296b97351347cf2b057d1424e50fc678f49abfd93b4fb940f6c0681e3f7149"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c4b641d3fc8462cad3376e2276ee9f5f839c98b4ec8b463d0de9ce1d28748f00"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "26ff34844023f8f9d32411a53e5dcc4051c8bf143abf0fc76eabbbb5ec322b6d"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-05T00:55:10.267959344Z | 2026-12-05T01:55:10.267959344Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T00:10:51.867Z. Fetched UTC: 2026-12-05T00:55:15.240578197Z. Reference-only from 2026-12-05T01:10:51.867Z; no immediate purchase advice from 2026-12-05T03:10:51.867Z. Evaluate against the reader's current clock.

Rows: 87; listed: 75; listed at this observation: 75; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 880000 | 35 | unknown | unknown | 2026-12-05T00:10:51.867Z | listed |
| 610511015 | Wrathful Ego | 4840000 | 45 | unknown | unknown | 2026-12-05T00:10:51.867Z | listed |
| 610511013 | Wrathful Mind | 3989999 | 76 | unknown | unknown | 2026-12-05T00:10:51.867Z | listed |
| 610511014 | Wrathful Will | 3889999 | 41 | unknown | unknown | 2026-12-05T00:10:51.867Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 2 |
| 610650015 | Pure Yggdrasil Log | thin\_listing\_risk | 500 | 2 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 150000 | 2 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5800 | 3 |
| 610660028 | Fine Sapphire Gemstone | thin\_listing\_risk | 8000 | 1 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 190000 | 3 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 999999 | 2 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 13999 | 2 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 13900 | 1 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 3 |

Showing up to 12 of 26 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
