---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-15T11:44:24.104Z"
x-argyros-observed-at: "2026-12-15T10:44:24.104Z"
x-argyros-expired-after: "2026-12-15T13:44:24.104Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "6e21f5b78d8539f96c5c69bf53224cb13a70fa80392665fa2a13fe8e535c18fc"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "1dcee484de2896e5611ab89969da4b4a0a27d9749b23d77cb1a9f03d0ddfdb1f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1cdf02dbd65901fa4dec7b2a8e08768c9c96cce3bffeec807d5962eb89a62c24"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "1cb94dfcafd8903b5218a87b7fc9da0375eb89ea22d241bb4e1b0ea300e2c4fd"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-15T11:02:29.286116464Z | 2026-12-15T12:02:29.286116464Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-15T10:44:24.104Z. Fetched UTC: 2026-12-15T11:02:30.549537327Z. Reference-only from 2026-12-15T11:44:24.104Z; no immediate purchase advice from 2026-12-15T13:44:24.104Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 855000 | 71 | -1.7240249701436439 | 3599 | 2026-12-15T10:44:24.104Z | listed |
| 610511015 | Wrathful Ego | 4439900 | 43 | 3.0140406195366816 | 3599 | 2026-12-15T10:44:24.104Z | listed |
| 610511013 | Wrathful Mind | 3918985 | 39 | 0.7451156812339331 | 3599 | 2026-12-15T10:44:24.104Z | listed |
| 610511014 | Wrathful Will | 3099981 | 72 | -0.0006129032258064516 | 3599 | 2026-12-15T10:44:24.104Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620014 | Fine Orichalcum Ore | ask\_drop\_watch | 2800 | 6 |
| 610660026 | Diamond Gemstone | ask\_drop\_watch | 2700 | 21 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 120000 | 34 |
| 610660029 | Fine Diamond Gemstone | ask\_rise\_watch | 7799 | 15 |
| 602460004 | Sealed Forest Spirit Wings | ask\_drop\_watch | 330000 | 17 |
| 610650014 | Fine Asvata Log | ask\_drop\_watch | 10999 | 7 |
| 610650016 | Pure Asvata Log | ask\_drop\_watch | 127999 | 19 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 1000 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9998 | 4 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
