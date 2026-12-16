---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T14:44:23.549Z"
x-argyros-observed-at: "2026-12-16T13:44:23.549Z"
x-argyros-expired-after: "2026-12-16T16:44:23.549Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b8833691fa4d095a78244590465b62fb1a98bc7e43a879d02571d71f30c5bb4b"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "49fe931fd88399516afbae49496d6730645cf680a8e641ef0f7510adf14174f8"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "72eea98ad307f5b49901a20231b9a49e8848814693ea2b3da1e89532513673f1"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "10143c67d1c660bbe8d68f745ac09e6f9f5dc52bcb98895716369e1e3dfa3d02"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T14:14:58.180515836Z | 2026-12-16T15:14:58.180515836Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T13:44:23.549Z. Fetched UTC: 2026-12-16T14:14:59.210400723Z. Reference-only from 2026-12-16T14:44:23.549Z; no immediate purchase advice from 2026-12-16T16:44:23.549Z. Evaluate against the reader's current clock.

Rows: 91; listed: 73; listed at this observation: 73; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 93; accepted: 91; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 960000 | 9 | unknown | unknown | 2026-12-16T13:44:23.549Z | listed |
| 610511015 | Wrathful Ego | 4689990 | 20 | unknown | unknown | 2026-12-16T13:44:23.549Z | listed |
| 610511013 | Wrathful Mind | 3666665 | 16 | unknown | unknown | 2026-12-16T13:44:23.549Z | listed |
| 610511014 | Wrathful Will | 2500000 | 11 | unknown | unknown | 2026-12-16T13:44:23.549Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 516520001 | Amplify Stone (Heroic) | thin\_listing\_risk | 660000 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 950000 | 2 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 7800 | 3 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999999 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 950000 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 4666 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 220000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 25000 | 1 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 34500 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 58000 | 2 |
| 610730025 | Enhanced Robust Balaur Scale | thin\_listing\_risk | 320000 | 3 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
