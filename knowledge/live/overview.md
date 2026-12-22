---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-22T09:44:25.602Z"
x-argyros-observed-at: "2026-12-22T08:44:25.602Z"
x-argyros-expired-after: "2026-12-22T11:44:25.602Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2e8d651e52c3d501ca97d900f4b2558c93dc37320a9499da94f4a0974bab896b"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "d6af94677642c5893d255969608779fdf76ad9d42f58afb653f174e43392d8be"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "ab4fcf557689a33ecc068ff6657cdaf078844b8eff3e83e5446d3696560a9771"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "56fdaca630dfa7cad4753ec9dafaaca266baa19b28d770a8df3e1869c7401b60"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-22T09:02:32.703652974Z | 2026-12-22T10:02:32.703652974Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-22T08:44:25.602Z. Fetched UTC: 2026-12-22T09:02:33.701391065Z. Reference-only from 2026-12-22T09:44:25.602Z; no immediate purchase advice from 2026-12-22T11:44:25.602Z. Evaluate against the reader's current clock.

Rows: 93; listed: 74; listed at this observation: 74; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 820000 | 91 | unknown | unknown | 2026-12-22T08:44:25.602Z | listed |
| 610511015 | Wrathful Ego | 3300000 | 28 | unknown | unknown | 2026-12-22T08:44:25.602Z | listed |
| 610511013 | Wrathful Mind | 2650000 | 27 | unknown | unknown | 2026-12-22T08:44:25.602Z | listed |
| 610511014 | Wrathful Will | 3199999 | 15 | unknown | unknown | 2026-12-22T08:44:25.602Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 71500000 | 1 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 1992 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 16000 | 3 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 15500 | 3 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 100000 | 1 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
