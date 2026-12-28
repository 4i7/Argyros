---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-28T21:44:22.221Z"
x-argyros-observed-at: "2026-12-28T20:44:22.221Z"
x-argyros-expired-after: "2026-12-28T23:44:22.221Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "bfa652d7378328cc0e8d7bb9e8a1ea984fb8e5bab97e595da32ae1357cee45be"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "36f0bb3814bd4c379407008d42f803aa95d1fb35e420c84a2e5f17b2793ef9c3"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "ee3bbcafbe2472ec4408246e408cc269f0aae1bcd59f84b27e663504e0c6c278"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "529d916d73090fcf7e252ad97f0cf730710d7c9050a1427987e1ff9338c2a226"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-28T21:06:44.825725263Z | 2026-12-28T22:06:44.825725263Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-28T20:44:22.221Z. Fetched UTC: 2026-12-28T21:06:46.929322433Z. Reference-only from 2026-12-28T21:44:22.221Z; no immediate purchase advice from 2026-12-28T23:44:22.221Z. Evaluate against the reader's current clock.

Rows: 93; listed: 76; listed at this observation: 76; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 949998 | 45 | unknown | unknown | 2026-12-28T20:44:22.221Z | listed |
| 610511015 | Wrathful Ego | 2747999 | 10 | unknown | unknown | 2026-12-28T20:44:22.221Z | listed |
| 610511013 | Wrathful Mind | 2199995 | 13 | unknown | unknown | 2026-12-28T20:44:22.221Z | listed |
| 610511014 | Wrathful Will | 2700000 | 22 | unknown | unknown | 2026-12-28T20:44:22.221Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 900000 | 1 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 65000000 | 2 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 140000 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 228000 | 3 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 1150000 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 4 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 4900 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 47998 | 2 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 100000 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 133333 | 4 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
