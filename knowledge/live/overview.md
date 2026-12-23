---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-23T10:44:24.522Z"
x-argyros-observed-at: "2026-12-23T09:44:24.522Z"
x-argyros-expired-after: "2026-12-23T12:44:24.522Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "1cbc58104c78e1072b69d54f3d0bf56b84d921b7b6adb3d89dc56b3bdfe6c99a"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "03d3c0f5e5e0e72dbf6acb3f2ee8e87c704cd77912480a3a0e703095f7d95781"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "5c6112c067c194ae57eb116210aceb75587dc46791d5b212db5c198851eacb38"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "f1954ae1c7abb5101cfa508126a0318ee349bf1fcaea1cbc43366f05c997612c"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-23T10:38:26.436343429Z | 2026-12-23T11:38:26.436343429Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-23T09:44:24.522Z. Fetched UTC: 2026-12-23T10:38:27.426947044Z. Reference-only from 2026-12-23T10:44:24.522Z; no immediate purchase advice from 2026-12-23T12:44:24.522Z. Evaluate against the reader's current clock.

Rows: 93; listed: 78; listed at this observation: 78; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 845555 | 55 | 0 | 3598 | 2026-12-23T09:44:24.522Z | listed |
| 610511015 | Wrathful Ego | 3299999 | 36 | 14.230769763313774 | 3598 | 2026-12-23T09:44:24.522Z | listed |
| 610511013 | Wrathful Mind | 2899111 | 30 | 0 | 3598 | 2026-12-23T09:44:24.522Z | listed |
| 610511014 | Wrathful Will | 2999999 | 47 | 3.4482770511300176 | 3598 | 2026-12-23T09:44:24.522Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610610013 | Odyle | ask\_rise\_watch | 6000 | 45 |
| 610511015 | Wrathful Ego | ask\_rise\_watch | 3299999 | 36 |
| 610511019 | Maddened Wrathful Curse | ask\_rise\_watch | 20000000 | 5 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 559996 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 1 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 4990 | 3 |
| 610670044 | Calendula | thin\_listing\_risk | 3500 | 3 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 5280 | 4 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 1 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
