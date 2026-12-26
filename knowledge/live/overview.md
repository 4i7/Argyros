---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-26T18:44:23.727Z"
x-argyros-observed-at: "2026-12-26T17:44:23.727Z"
x-argyros-expired-after: "2026-12-26T20:44:23.727Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "bd5fbcde01ca55326d29aeba55bd106713f37cc13f9acaa6d44a9fcb1f0dd055"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "cd2f50b8abdbf3c10f6afbd6eaff1c7a39040d819bd3f077a136a01f94ee7725"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "310e2e44442725ef257403ccbbd0fb08fc3616be0bd1891ab4d2cdb4caa77c03"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "89bdc0c12ef4352bc5665841a6eabecb7df8888ca462d256060f66dd1621a221"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-26T18:29:31.771033579Z | 2026-12-26T19:29:31.771033579Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-26T17:44:23.727Z. Fetched UTC: 2026-12-26T18:29:33.05950422Z. Reference-only from 2026-12-26T18:44:23.727Z; no immediate purchase advice from 2026-12-26T20:44:23.727Z. Evaluate against the reader's current clock.

Rows: 93; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 940000 | 30 | -14.545454545454545 | 3598 | 2026-12-26T17:44:23.727Z | listed |
| 610511015 | Wrathful Ego | 2650000 | 68 | -7.017543859649122 | 3598 | 2026-12-26T17:44:23.727Z | listed |
| 610511013 | Wrathful Mind | 1869999 | 76 | 0 | 3598 | 2026-12-26T17:44:23.727Z | listed |
| 610511014 | Wrathful Will | 2400000 | 43 | -4 | 3598 | 2026-12-26T17:44:23.727Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530011 | Raw Leather | ask\_drop\_watch | 10500 | 10 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 900000 | 27 |
| 610620013 | Orichalcum Ore | ask\_rise\_watch | 5500 | 24 |
| 610740015 | Magic Crystal | ask\_drop\_watch | 2000 | 5 |
| 610610016 | Radiant Odyle | ask\_drop\_watch | 940000 | 30 |
| 610610013 | Odyle | ask\_rise\_watch | 4600 | 48 |
| 610680050 | Ohkra | thin\_listing\_risk | 5100 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 169999 | 3 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 550000 | 1 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 75000000 | 4 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1295 | 4 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 800 | 3 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
