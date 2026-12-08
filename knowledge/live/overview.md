---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-08T16:44:24.691Z"
x-argyros-observed-at: "2026-12-08T15:44:24.691Z"
x-argyros-expired-after: "2026-12-08T18:44:24.691Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "5e1e413f7a6488eea6d24fd9072d41855e342d8e9e6564de637a4417661ed8bd"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "36d797a0d8b6eb1787520ae3939de24602786d0698a3dd027d3281c4fd57ddb1"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c4aa544cb91d01bae819201017b717b24dacb90919f84ffbc08c8d54ff3024c8"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "31628a33f8e40596b323ff1c77a8b179a51677419d66ecd9181a8c884d89ba74"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-08T16:06:27.084747673Z | 2026-12-08T17:06:27.084747673Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-08T15:44:24.691Z. Fetched UTC: 2026-12-08T16:06:28.180335362Z. Reference-only from 2026-12-08T16:44:24.691Z; no immediate purchase advice from 2026-12-08T18:44:24.691Z. Evaluate against the reader's current clock.

Rows: 87; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 888888 | 33 | 1.01 | 3598 | 2026-12-08T15:44:24.691Z | listed |
| 610511015 | Wrathful Ego | 5980000 | 10 | 19.6 | 3598 | 2026-12-08T15:44:24.691Z | listed |
| 610511013 | Wrathful Mind | 4999999 | 7 | 11.111212345791495 | 3598 | 2026-12-08T15:44:24.691Z | listed |
| 610511014 | Wrathful Will | 3500000 | 22 | 2.941237024257073 | 3598 | 2026-12-08T15:44:24.691Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460002 | Sealed Blue Wave Wings | ask\_rise\_watch | 522222 | 6 |
| 610660027 | Ruby Gemstone | ask\_drop\_watch | 1988 | 12 |
| 610660030 | Fine Ruby Gemstone | ask\_drop\_watch | 7000 | 5 |
| 610511015 | Wrathful Ego | ask\_rise\_watch | 5980000 | 10 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 150000 | 26 |
| 610511013 | Wrathful Mind | ask\_rise\_watch | 4999999 | 7 |
| 602460006 | Sealed Dark Veil Wings | ask\_rise\_watch | 333332 | 23 |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 333333 | 5 |
| 610610013 | Odyle | ask\_drop\_watch | 5888 | 32 |
| 610620013 | Orichalcum Ore | ask\_drop\_watch | 2500 | 15 |
| 610730022 | Enhanced Thick Balaur Scale | ask\_drop\_watch | 40000 | 7 |
| 610610015 | Pure Odyle | ask\_drop\_watch | 141500 | 48 |

Showing up to 12 of 31 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
