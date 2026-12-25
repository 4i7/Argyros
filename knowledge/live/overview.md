---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-25T10:44:23.049Z"
x-argyros-observed-at: "2026-12-25T09:44:23.049Z"
x-argyros-expired-after: "2026-12-25T12:44:23.049Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "25d88fc34647684b33db86362884bb68f66ed8e345a381106a0eca890d3fecd2"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "e70bcc47c4e60a13b1124a2955556e31244dedc6b5b761ae0e2fd583ca75308c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "03be24ae8029ba14f628b4609dc8b61e70f1e402fd22bb86d3d4bafa84d99b57"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "fc4ec58e2e043185b4e736d1b80591598238aba90381dd2d0c011ac2c4ca2f1d"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-25T10:02:26.213223883Z | 2026-12-25T11:02:26.213223883Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-25T09:44:23.049Z. Fetched UTC: 2026-12-25T10:02:27.522650656Z. Reference-only from 2026-12-25T10:44:23.049Z; no immediate purchase advice from 2026-12-25T12:44:23.049Z. Evaluate against the reader's current clock.

Rows: 93; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 999999 | 24 | -9.090917355379414 | 3595 | 2026-12-25T09:44:23.049Z | listed |
| 610511015 | Wrathful Ego | 3049999 | 48 | 5.576957492626053 | 3595 | 2026-12-25T09:44:23.049Z | listed |
| 610511013 | Wrathful Mind | 2222221 | 45 | -9.297102040816327 | 3595 | 2026-12-25T09:44:23.049Z | listed |
| 610511014 | Wrathful Will | 2777770 | 28 | 6.837307692307692 | 3595 | 2026-12-25T09:44:23.049Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 200000 | 12 |
| 610720011 | Strong Leather | ask\_rise\_watch | 24000 | 9 |
| 610620014 | Fine Orichalcum Ore | ask\_drop\_watch | 6700 | 33 |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 48999 | 38 |
| 610511013 | Wrathful Mind | ask\_drop\_watch | 2222221 | 45 |
| 610610016 | Radiant Odyle | ask\_drop\_watch | 999999 | 24 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 1350000 | 3 |
| 610680054 | Pujery | thin\_listing\_risk | 3980 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 150000 | 2 |
| 610530011 | Raw Leather | thin\_listing\_risk | 8498 | 3 |
| 610680050 | Ohkra | thin\_listing\_risk | 5149 | 2 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1050000 | 2 |

Showing up to 12 of 29 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
