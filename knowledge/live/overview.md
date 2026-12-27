---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-27T23:44:25.158Z"
x-argyros-observed-at: "2026-12-27T22:44:25.158Z"
x-argyros-expired-after: "2026-12-28T01:44:25.158Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "742d9f7ea86a12a60d79b8f22b2f9051b2d152c08c414705b1471dd966bf0f6e"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "04fcc16c8a53d27125e5fe2518520cec417dae52ce1b490772dc189b0c782b86"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "55233328f1d32e8495b5c095ae2a48429f7416c4f0eb09dacc6b4ffe2dbd9cfa"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "30bd976f4ddf1355ee0d0b438bfd7139fff61108c0cc575aee730e8eef5c8875"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-27T23:00:00.039730411Z | 2026-12-28T00:00:00.039730411Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-27T22:44:25.158Z. Fetched UTC: 2026-12-27T23:00:01.776285658Z. Reference-only from 2026-12-27T23:44:25.158Z; no immediate purchase advice from 2026-12-28T01:44:25.158Z. Evaluate against the reader's current clock.

Rows: 93; listed: 75; listed at this observation: 75; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1099800 | 10 | unknown | unknown | 2026-12-27T22:44:25.158Z | listed |
| 610511015 | Wrathful Ego | 2900000 | 10 | unknown | unknown | 2026-12-27T22:44:25.158Z | listed |
| 610511013 | Wrathful Mind | 2100000 | 13 | unknown | unknown | 2026-12-27T22:44:25.158Z | listed |
| 610511014 | Wrathful Will | 2529994 | 17 | unknown | unknown | 2026-12-27T22:44:25.158Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 97999999 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1680 | 1 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 9500 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 190000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1150000 | 4 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 4000 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 299999 | 1 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15000 | 4 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 2900 | 2 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
