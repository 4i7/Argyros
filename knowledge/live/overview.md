---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-12T09:44:23.036Z"
x-argyros-observed-at: "2026-12-12T08:44:23.036Z"
x-argyros-expired-after: "2026-12-12T11:44:23.036Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "1cc73e9c6db5e3f5e0287464e30845dd53cf1d48019c466bd477456f0ce40647"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "22f20db37002098b10c223a06c316671068da2c19fb17c047d193567c24fe631"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "0226c5de863c634d177d14c2dac8a2df4df8d174a60c96d5b85c8990968e876d"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "a6ba25eb00cf5acb938d61158c685e13320c7b880ad43ccc90e9f61fab7324f5"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-12T09:02:22.130951165Z | 2026-12-12T10:02:22.130951165Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-12T08:44:23.036Z. Fetched UTC: 2026-12-12T09:02:23.414094484Z. Reference-only from 2026-12-12T09:44:23.036Z; no immediate purchase advice from 2026-12-12T11:44:23.036Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 27 | -6.966020350171809 | 3599 | 2026-12-12T08:44:23.036Z | listed |
| 610511015 | Wrathful Ego | 4879700 | 47 | -0.0061270504358709905 | 3599 | 2026-12-12T08:44:23.036Z | listed |
| 610511013 | Wrathful Mind | 4000000 | 61 | -5.882352941176471 | 3599 | 2026-12-12T08:44:23.036Z | listed |
| 610511014 | Wrathful Will | 3380000 | 58 | 0 | 3599 | 2026-12-12T08:44:23.036Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 25000 | 11 |
| 610660031 | Pure Sapphire Gemstone | ask\_drop\_watch | 190000 | 16 |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 166666 | 29 |
| 610660026 | Diamond Gemstone | ask\_drop\_watch | 3500 | 21 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 1300 | 1 |
| 610530010 | Artisan's Ultimate Refining Stone | thin\_listing\_risk | 800000 | 3 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 998888 | 2 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 930000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 830000 | 3 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 400000 | 2 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
