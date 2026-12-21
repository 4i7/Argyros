---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-21T19:44:24.501Z"
x-argyros-observed-at: "2026-12-21T18:44:24.501Z"
x-argyros-expired-after: "2026-12-21T21:44:24.501Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e295e204ad07d9974b5c089bc485218507bd876f69c04c7349d40df1a13f0c79"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2d6e4cba0b2113fbb4e06ce68a0e027ba5c6ed4c5860db1a96cf0334251846d6"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "04e2409ff470ae52c851be541570e795169b333b38ebc9437178e61e61fcd0cf"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "5caeda0aaf4fa75cb6a649f966999d86485def3c83c38552a08862594ac38e76"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-21T19:02:28.567956741Z | 2026-12-21T20:02:28.567956741Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-21T18:44:24.501Z. Fetched UTC: 2026-12-21T19:02:29.566783649Z. Reference-only from 2026-12-21T19:44:24.501Z; no immediate purchase advice from 2026-12-21T21:44:24.501Z. Evaluate against the reader's current clock.

Rows: 92; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 860000 | 87 | 0 | 3598 | 2026-12-21T18:44:24.501Z | listed |
| 610511015 | Wrathful Ego | 3000000 | 75 | 0.00003333334444444815 | 3598 | 2026-12-21T18:44:24.501Z | listed |
| 610511013 | Wrathful Mind | 2700000 | 36 | 0 | 3598 | 2026-12-21T18:44:24.501Z | listed |
| 610511014 | Wrathful Will | 2922222 | 26 | 0.7624190936140031 | 3598 | 2026-12-21T18:44:24.501Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 219000 | 14 |
| 610660028 | Fine Sapphire Gemstone | ask\_rise\_watch | 11000 | 19 |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 55555 | 26 |
| 610660035 | Radiant Diamond Gemstone | ask\_drop\_watch | 800000 | 21 |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 549997 | 20 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 600000 | 3 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 155000 | 4 |
| 610530011 | Raw Leather | thin\_listing\_risk | 8885 | 2 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2496 | 3 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 1993 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |

Showing up to 12 of 27 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
