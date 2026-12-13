---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-13T12:44:22.973Z"
x-argyros-observed-at: "2026-12-13T11:44:22.973Z"
x-argyros-expired-after: "2026-12-13T14:44:22.973Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "f8a85ba2a190da5d7b5b4650c56eac7cb961446937bccfb6cc98da30ab2a902d"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "e3a4b47266d0884eb256a847d0b58bff208b9271a04724cef1c7e91453f265b4"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "be75e72c87345af438ba613db6ab264d9205bd43c385421adb8b109b3ad4a59e"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "21f62986df4000db5e918cb8b6e255fe942ebbff41c5a572cf6f9b2193777384"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-13T12:02:24.648068857Z | 2026-12-13T13:02:24.648068857Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-13T11:44:22.973Z. Fetched UTC: 2026-12-13T12:02:25.800843768Z. Reference-only from 2026-12-13T12:44:22.973Z; no immediate purchase advice from 2026-12-13T14:44:22.973Z. Evaluate against the reader's current clock.

Rows: 87; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 979998 | 21 | -0.00020408163265306123 | 3600 | 2026-12-13T11:44:22.973Z | listed |
| 610511015 | Wrathful Ego | 4749999 | 46 | 2.1505380968899135 | 3600 | 2026-12-13T11:44:22.973Z | listed |
| 610511013 | Wrathful Mind | 3930000 | 82 | -0.5054727053346788 | 3600 | 2026-12-13T11:44:22.973Z | listed |
| 610511014 | Wrathful Will | 3150000 | 56 | 1.613329346219839 | 3600 | 2026-12-13T11:44:22.973Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 200000 | 14 |
| 610660031 | Pure Sapphire Gemstone | ask\_drop\_watch | 140000 | 9 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 1100 | 4 |
| 610680053 | Conide | thin\_listing\_risk | 5050 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 949999 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 12000 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4400 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 10000154 | 1 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 1000015 | 2 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
