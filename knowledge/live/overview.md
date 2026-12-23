---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-23T06:44:25.34Z"
x-argyros-observed-at: "2026-12-23T05:44:25.34Z"
x-argyros-expired-after: "2026-12-23T08:44:25.34Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c1dfa3aad688a60b6413317515ba96fed9ccb4b84bfa3a7d16bc3dbed0986846"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "f9423426494a4a46f5046bdad4d18e9472e7638f05c671afdd17dd2ca09eecf5"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "7e101ebe211ecb03bfd23e77dba9fc085bad5dce14eac40f26525f439171a53c"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "4f58d727bb879c6159926f346458b3785f77e2cbca35d6d05ee5946c958af1fd"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-23T06:02:24.946875445Z | 2026-12-23T07:02:24.946875445Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-23T05:44:25.34Z. Fetched UTC: 2026-12-23T06:02:25.740917726Z. Reference-only from 2026-12-23T06:44:25.34Z; no immediate purchase advice from 2026-12-23T08:44:25.34Z. Evaluate against the reader's current clock.

Rows: 93; listed: 77; listed at this observation: 77; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 829982 | 63 | -0.00012048439546352154 | 3599 | 2026-12-23T05:44:25.34Z | listed |
| 610511015 | Wrathful Ego | 2888888 | 70 | -3.6679941591663843 | 3599 | 2026-12-23T05:44:25.34Z | listed |
| 610511013 | Wrathful Mind | 2899998 | 32 | 0 | 3599 | 2026-12-23T05:44:25.34Z | listed |
| 610511014 | Wrathful Will | 2899999 | 56 | 0 | 3599 | 2026-12-23T05:44:25.34Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620013 | Orichalcum Ore | ask\_drop\_watch | 2000 | 15 |
| 610660029 | Fine Diamond Gemstone | ask\_rise\_watch | 8899 | 19 |
| 610610013 | Odyle | ask\_rise\_watch | 4999 | 45 |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 55544 | 10 |
| 610660034 | Radiant Sapphire Gemstone | ask\_rise\_watch | 940000 | 12 |
| 610650016 | Pure Asvata Log | ask\_drop\_watch | 175000 | 8 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 458999 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610670044 | Calendula | thin\_listing\_risk | 3500 | 3 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 5280 | 4 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |

Showing up to 12 of 26 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
