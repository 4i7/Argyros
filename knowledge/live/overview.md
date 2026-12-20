---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T04:44:23.57Z"
x-argyros-observed-at: "2026-12-20T03:44:23.57Z"
x-argyros-expired-after: "2026-12-20T06:44:23.57Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "12c21ca45d930288f51a1c2e8e4c3e5a1104f7c264aac4f01cdacc63d0b66442"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "34696e0185b8fa997ae5ac698056969e73937649f2143ec7d1b15d7112ac33c5"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "01ca036786f42115c3ac800cbda6671e677d74b0b8e92b0207efe7c37101ec5b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "897450748373c3d6d24fc7b684de4d4b3c53af65a26f157169fd6bdad438be53"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T04:02:32.745841567Z | 2026-12-20T05:02:32.745841567Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T03:44:23.57Z. Fetched UTC: 2026-12-20T04:02:33.837863398Z. Reference-only from 2026-12-20T04:44:23.57Z; no immediate purchase advice from 2026-12-20T06:44:23.57Z. Evaluate against the reader's current clock.

Rows: 92; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 988869 | 68 | -1.113001113001113 | 3599 | 2026-12-20T03:44:23.57Z | listed |
| 610511015 | Wrathful Ego | 3700000 | 52 | 0 | 3599 | 2026-12-20T03:44:23.57Z | listed |
| 610511013 | Wrathful Mind | 2900000 | 32 | 0 | 3599 | 2026-12-20T03:44:23.57Z | listed |
| 610511014 | Wrathful Will | 3400000 | 17 | -2.547662075419511 | 3599 | 2026-12-20T03:44:23.57Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | ask\_rise\_watch | 888888 | 12 |
| 602460003 | Sealed Ancient Aullaeu Wings | ask\_rise\_watch | 520000 | 12 |
| 610660033 | Pure Ruby Gemstone | ask\_rise\_watch | 288888 | 6 |
| 610650012 | Asvata Log | ask\_rise\_watch | 5600 | 10 |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 499999 | 15 |
| 610610014 | Fine Odyle | ask\_rise\_watch | 9980 | 59 |
| 610610013 | Odyle | ask\_drop\_watch | 4500 | 79 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 9000 | 2 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2500 | 2 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1266666 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 168000 | 3 |

Showing up to 12 of 29 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
