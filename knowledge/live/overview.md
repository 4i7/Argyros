---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-05T22:44:23.437Z"
x-argyros-observed-at: "2026-12-05T21:44:23.437Z"
x-argyros-expired-after: "2026-12-06T00:44:23.437Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "a5698276ec30f5e2a7aacfb1ad79a49e8e356f0e75082daaac7dc0496b0529d4"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a1149017dd2be81b0aaca385bb9e3cc06ac3dc99babdf9c962304411c58e0a21"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "34b72023ad7148dd08bef1e032fec6b4246a78e17c7dd514e9f6f49a7b45af3d"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "5a6b0e8e1ddc5fb758bb0570c4571afe74aac963187a374eb7019910b08cfe19"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-05T22:22:35.652074885Z | 2026-12-05T23:22:35.652074885Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T21:44:23.437Z. Fetched UTC: 2026-12-05T22:22:36.82070577Z. Reference-only from 2026-12-05T22:44:23.437Z; no immediate purchase advice from 2026-12-06T00:44:23.437Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899999 | 32 | 1.1234831460674157 | 3598 | 2026-12-05T21:44:23.437Z | listed |
| 610511015 | Wrathful Ego | 4600000 | 27 | -2.1255771399391477 | 3598 | 2026-12-05T21:44:23.437Z | listed |
| 610511013 | Wrathful Mind | 4444441 | 20 | -0.000045000014625004756 | 3598 | 2026-12-05T21:44:23.437Z | listed |
| 610511014 | Wrathful Will | 3580000 | 63 | -0.5555279320910923 | 3598 | 2026-12-05T21:44:23.437Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660025 | Sapphire Gemstone | ask\_rise\_watch | 4100 | 31 |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 25890 | 6 |
| 610530001 | Refining Stone | ask\_rise\_watch | 350 | 26 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 210000 | 4 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 13800 | 4 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680049 | Morfa | thin\_listing\_risk | 3500 | 1 |
| 610680053 | Conide | thin\_listing\_risk | 5500 | 3 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 4500 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33333 | 3 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
