---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T08:44:26.944Z"
x-argyros-observed-at: "2026-12-18T07:44:26.944Z"
x-argyros-expired-after: "2026-12-18T10:44:26.944Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "40755190cedf774f6182a31db95082895a0213ab3bc52b0850c20f9a70217c0e"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "cd2d89009ddc780516d2831faaa61cb506a5c87ee67e5c21e64feb8662654db6"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "63046660de1b26a8ff5396bd4c231ca1605822301d4b812e34728d17e51c4a53"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "712752311fa099d4bfac08505a30c1a88de81b4300e39979b26eafec0104fc5a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T08:30:42.402286325Z | 2026-12-18T09:30:42.402286325Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T07:44:26.944Z. Fetched UTC: 2026-12-18T08:30:43.508458416Z. Reference-only from 2026-12-18T08:44:26.944Z; no immediate purchase advice from 2026-12-18T10:44:26.944Z. Evaluate against the reader's current clock.

Rows: 92; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 948000 | 37 | unknown | unknown | 2026-12-18T07:44:26.944Z | listed |
| 610511015 | Wrathful Ego | 4000000 | 49 | unknown | unknown | 2026-12-18T07:44:26.944Z | listed |
| 610511013 | Wrathful Mind | 3199996 | 55 | unknown | unknown | 2026-12-18T07:44:26.944Z | listed |
| 610511014 | Wrathful Will | 3555555 | 49 | unknown | unknown | 2026-12-18T07:44:26.944Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 68000000 | 1 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 4000 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 74999 | 1 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 4000 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 9600 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 190000 | 3 |
| 610670044 | Calendula | thin\_listing\_risk | 5200 | 2 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 4599 | 2 |
| 610680054 | Pujery | thin\_listing\_risk | 4500 | 3 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 70000 | 4 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
