---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-10T07:44:23.096Z"
x-argyros-observed-at: "2026-12-10T06:44:23.096Z"
x-argyros-expired-after: "2026-12-10T09:44:23.096Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "3b678b37e4337c992ca02edfb03b4f5b343de970add2882c6fe227fdc4bd9900"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "623fb0744116f75c9c7c562b7a908f1c45804cd82eaac19899db061225189659"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "b86d6fafc0d554be78d44a9fc601f2a7a79fa1cb600543937efdb7705fb69216"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "c5bc002fdcffe7135333b19a5e481729a37836e034ab7b1ecc6e7b8c70096755"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-10T07:02:21.379104338Z | 2026-12-10T08:02:21.379104338Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-10T06:44:23.096Z. Fetched UTC: 2026-12-10T07:02:22.294315735Z. Reference-only from 2026-12-10T07:44:23.096Z; no immediate purchase advice from 2026-12-10T09:44:23.096Z. Evaluate against the reader's current clock.

Rows: 87; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 864999 | 24 | 1.7765619484645252 | 3599 | 2026-12-10T06:44:23.096Z | listed |
| 610511015 | Wrathful Ego | 4949999 | 37 | 3.34027139874739 | 3599 | 2026-12-10T06:44:23.096Z | listed |
| 610511013 | Wrathful Mind | 4699999 | 46 | -1.4675262054507336 | 3599 | 2026-12-10T06:44:23.096Z | listed |
| 610511014 | Wrathful Will | 4000000 | 24 | -4.48901623686724 | 3599 | 2026-12-10T06:44:23.096Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460005 | Sealed Kromede Wings | ask\_drop\_watch | 399999 | 12 |
| 602460001 | Sealed Black Fragment Wings | ask\_drop\_watch | 300000 | 7 |
| 610660032 | Pure Diamond Gemstone | ask\_rise\_watch | 144000 | 11 |
| 610660027 | Ruby Gemstone | ask\_drop\_watch | 1800 | 27 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 1000000 | 9 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 4800 | 2 |
| 610530011 | Raw Leather | thin\_listing\_risk | 8888 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 6666 | 2 |
| 610680051 | Raydam | thin\_listing\_risk | 3988 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 2600000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 4 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9500 | 1 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
