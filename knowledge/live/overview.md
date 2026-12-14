---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-14T04:44:23.666Z"
x-argyros-observed-at: "2026-12-14T03:44:23.666Z"
x-argyros-expired-after: "2026-12-14T06:44:23.666Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "14f308b41912056f41f10131e043a345ea09a3490e82e989b0bab453ee0b16fc"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "21842311bed2c8ea4d1bc7a7fea4934f9674d348bd571cdd35d7080814e7a28f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "4c47757bc2b6ea03d1d9927dbf130493069836229cbec6754367b72e3ba7c1c7"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "5e9400ec242ca5eba5071b0747e8843dc4227491280c17556ab409ab0722cc70"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-14T04:02:27.922691353Z | 2026-12-14T05:02:27.922691353Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-14T03:44:23.666Z. Fetched UTC: 2026-12-14T04:02:29.242343898Z. Reference-only from 2026-12-14T04:44:23.666Z; no immediate purchase advice from 2026-12-14T06:44:23.666Z. Evaluate against the reader's current clock.

Rows: 87; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 988888 | 49 | -0.11212143862916894 | 3599 | 2026-12-14T03:44:23.666Z | listed |
| 610511015 | Wrathful Ego | 4479998 | 60 | -0.00002232143355389142 | 3599 | 2026-12-14T03:44:23.666Z | listed |
| 610511013 | Wrathful Mind | 3900000 | 60 | 0 | 3599 | 2026-12-14T03:44:23.666Z | listed |
| 610511014 | Wrathful Will | 2888884 | 54 | -0.00013846158106510187 | 3599 | 2026-12-14T03:44:23.666Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531001 | Fresh Raw Meat | ask\_drop\_watch | 5500 | 21 |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_rise\_watch | 690000 | 37 |
| 602460001 | Sealed Black Fragment Wings | ask\_rise\_watch | 399998 | 17 |
| 602460003 | Sealed Ancient Aullaeu Wings | ask\_rise\_watch | 369999 | 36 |
| 610610015 | Pure Odyle | ask\_drop\_watch | 130000 | 40 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9996 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 144444 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4444 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 2 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
