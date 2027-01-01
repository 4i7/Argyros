---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2027-01-01T10:44:23.894Z"
x-argyros-observed-at: "2027-01-01T09:44:23.894Z"
x-argyros-expired-after: "2027-01-01T12:44:23.894Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "33e06b25bf16125e109ff76bc345b0198a047db3a01cf3ddf6bce1947c54af58"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "f5fd691ccfced74adaf62676061f72a1e182bed710137de8415a24a3390d3b94"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "5ba572e763bf6522580bbdd7c1d814b8c01b765a1539b344b0f27d754a1f6a99"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "945a8567af07fcbdf597880e7f8b7f2397dceca205e16f110f4d3ffe06eca211"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2027-01-01T10:35:39.399695266Z | 2027-01-01T11:35:39.399695266Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2027-01-01T09:44:23.894Z. Fetched UTC: 2027-01-01T10:35:40.279365042Z. Reference-only from 2027-01-01T10:44:23.894Z; no immediate purchase advice from 2027-01-01T12:44:23.894Z. Evaluate against the reader's current clock.

Rows: 93; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 980000 | 20 | 0 | 3600 | 2027-01-01T09:44:23.894Z | listed |
| 610511015 | Wrathful Ego | 2995000 | 23 | 1.870748299319728 | 3600 | 2027-01-01T09:44:23.894Z | listed |
| 610511013 | Wrathful Mind | 2100000 | 38 | -2.2750371354858885 | 3600 | 2027-01-01T09:44:23.894Z | listed |
| 610511014 | Wrathful Will | 2500000 | 31 | -16.66663888887963 | 3600 | 2027-01-01T09:44:23.894Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660031 | Pure Sapphire Gemstone | ask\_drop\_watch | 200000 | 9 |
| 610740001 | Spiritstone Powder | ask\_drop\_watch | 530 | 10 |
| 610511014 | Wrathful Will | ask\_drop\_watch | 2500000 | 31 |
| 610650014 | Fine Asvata Log | ask\_drop\_watch | 7150 | 7 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 604999 | 23 |
| 610650012 | Asvata Log | thin\_listing\_risk | 44800 | 2 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 4100 | 2 |
| 610680054 | Pujery | thin\_listing\_risk | 7500 | 3 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 6555 | 3 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 11666 | 3 |
| 610730025 | Enhanced Robust Balaur Scale | thin\_listing\_risk | 180000 | 3 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 980000 | 3 |

Showing up to 12 of 32 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
