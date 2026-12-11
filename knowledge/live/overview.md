---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-11T04:44:26.447Z"
x-argyros-observed-at: "2026-12-11T03:44:26.447Z"
x-argyros-expired-after: "2026-12-11T06:44:26.447Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b76b8ea9025462215e1c8570d11bfc4dda368010c9d8d71e226311c6de1107a8"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "b41b4d999ecf7d5031f58ec807be862b5f0774a89e32dbad45367e946295fe18"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "50c0890c8c6e398e540b1f9279f437b3e568287bbced9d69647fc63f52bffa4d"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "f6e5304f98c5a0dc1abe36e010227013f8de2c3dec73a399e719c61fe01dc9b5"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-11T04:02:19.459642004Z | 2026-12-11T05:02:19.459642004Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-11T03:44:26.447Z. Fetched UTC: 2026-12-11T04:02:20.042894804Z. Reference-only from 2026-12-11T04:44:26.447Z; no immediate purchase advice from 2026-12-11T06:44:26.447Z. Evaluate against the reader's current clock.

Rows: 87; listed: 63; listed at this observation: 63; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 850000 | 20 | -4.49438202247191 | 3598 | 2026-12-11T03:44:26.447Z | listed |
| 610511015 | Wrathful Ego | 5099990 | 46 | 0.9901009704969713 | 3598 | 2026-12-11T03:44:26.447Z | listed |
| 610511013 | Wrathful Mind | 4600000 | 31 | -3.7208944077746633 | 3598 | 2026-12-11T03:44:26.447Z | listed |
| 610511014 | Wrathful Will | 3799999 | 39 | -0.000026315789473684212 | 3598 | 2026-12-11T03:44:26.447Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610512002 | Soft Balaur Meat | ask\_drop\_watch | 10000 | 33 |
| 610620016 | Radiant Orichalcum Ore | ask\_rise\_watch | 999999 | 16 |
| 610730011 | Asvata Wood | ask\_drop\_watch | 13000 | 5 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 160000 | 4 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 30000 | 2 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 1449 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610720011 | Strong Leather | thin\_listing\_risk | 25000 | 3 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 8000 | 1 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 8000 | 2 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
