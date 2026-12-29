---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-29T03:44:26.165Z"
x-argyros-observed-at: "2026-12-29T02:44:26.165Z"
x-argyros-expired-after: "2026-12-29T05:44:26.165Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "322b79cc3aea42e632673b7b23e2cb2b94e09be72717e4d2c303ac9a445c1424"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "10a72557cbcf80272968c7629ad37bc47448053219851e6c6fe1ec55ca8313e6"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "78bc7494ccd8d7394ea9fdef72108d971a7d2ea0a380c40342353e2d057d28b5"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "fe8a8ef2c1b3fd5e1540627879209a881b6504332413d852a3dd83853cdc0455"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-29T03:38:46.405446001Z | 2026-12-29T04:38:46.405446001Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-29T02:44:26.165Z. Fetched UTC: 2026-12-29T03:38:47.655226599Z. Reference-only from 2026-12-29T03:44:26.165Z; no immediate purchase advice from 2026-12-29T05:44:26.165Z. Evaluate against the reader's current clock.

Rows: 93; listed: 74; listed at this observation: 74; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 990000 | 37 | unknown | unknown | 2026-12-29T02:44:26.165Z | listed |
| 610511015 | Wrathful Ego | 3000000 | 2 | unknown | unknown | 2026-12-29T02:44:26.165Z | listed |
| 610511013 | Wrathful Mind | 2150000 | 12 | unknown | unknown | 2026-12-29T02:44:26.165Z | listed |
| 610511014 | Wrathful Will | 2700000 | 18 | unknown | unknown | 2026-12-29T02:44:26.165Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 900000 | 2 |
| 610511015 | Wrathful Ego | thin\_listing\_risk | 3000000 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 65000000 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 1600000 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 4 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 4900 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 47998 | 1 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 100000 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 133333 | 4 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 12000 | 2 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
