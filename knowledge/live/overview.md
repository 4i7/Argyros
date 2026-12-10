---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-10T00:44:26.347Z"
x-argyros-observed-at: "2026-12-09T23:44:26.347Z"
x-argyros-expired-after: "2026-12-10T02:44:26.347Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c17787f1c4f7b1b5077d4b8cecf2f420340667f6b584787095c176ee13fc25ff"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "8d876d95d8f9ae8661e39128c3e4fa274eef9143291fd3a4dae9c7338000b7ae"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "d28791d2c3dbcd5574d0d0155ab0800e725d2bff3e57b62e981a86784363ba0f"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "0ac5b3003eca482adb8709abc6dc4ffd6a85b8752b80da24d8740d76d53e23a0"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-10T00:02:36.323331716Z | 2026-12-10T01:02:36.323331716Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-09T23:44:26.347Z. Fetched UTC: 2026-12-10T00:02:37.816285998Z. Reference-only from 2026-12-10T00:44:26.347Z; no immediate purchase advice from 2026-12-10T02:44:26.347Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 845000 | 42 | 0 | 3599 | 2026-12-09T23:44:26.347Z | listed |
| 610511015 | Wrathful Ego | 5130000 | 40 | -0.384442263560629 | 3599 | 2026-12-09T23:44:26.347Z | listed |
| 610511013 | Wrathful Mind | 4597999 | 30 | -0.00002174858634188778 | 3599 | 2026-12-09T23:44:26.347Z | listed |
| 610511014 | Wrathful Will | 4000000 | 38 | -6.976722552726175 | 3599 | 2026-12-09T23:44:26.347Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | ask\_rise\_watch | 370000 | 8 |
| 610660033 | Pure Ruby Gemstone | ask\_drop\_watch | 144444 | 11 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 150000 | 28 |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 390000 | 9 |
| 610660031 | Pure Sapphire Gemstone | ask\_rise\_watch | 167000 | 11 |
| 610650016 | Pure Asvata Log | ask\_drop\_watch | 135000 | 20 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 10000900 | 2 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 500000 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1100 | 4 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 400 | 4 |
| 610680049 | Morfa | thin\_listing\_risk | 6666 | 3 |
| 610680050 | Ohkra | thin\_listing\_risk | 5500 | 4 |

Showing up to 12 of 24 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
