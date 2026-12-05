---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-05T06:10:52.439Z"
x-argyros-observed-at: "2026-12-05T05:10:52.439Z"
x-argyros-expired-after: "2026-12-05T08:10:52.439Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "78345655d23720bc06f5b39294e007de871cc044d7ae1ae60b02d56ced530763"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2b065a920f8a1f90586c877e2ea0c1fe29456fc584cd8f923b2b8fffbc803544"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "3abd040f98d438c5a3ab6c0e77b955290fec2780ec314ab10bc8ff7df4c15b8a"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "000b7eb52423c7515b52d08172c99ffb19f826805e9d6e1153d86de444a19aa5"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-05T05:22:50.612704111Z | 2026-12-05T06:22:50.612704111Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T05:10:52.439Z. Fetched UTC: 2026-12-05T05:22:54.22639527Z. Reference-only from 2026-12-05T06:10:52.439Z; no immediate purchase advice from 2026-12-05T08:10:52.439Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 21 | 0 | 3600 | 2026-12-05T05:10:52.439Z | listed |
| 610511015 | Wrathful Ego | 4980000 | 16 | 3.9907602747778346 | 3600 | 2026-12-05T05:10:52.439Z | listed |
| 610511013 | Wrathful Mind | 4299999 | 51 | -0.00002325581395348837 | 3600 | 2026-12-05T05:10:52.439Z | listed |
| 610511014 | Wrathful Will | 3555555 | 67 | -5.437190973493833 | 3600 | 2026-12-05T05:10:52.439Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620014 | Fine Orichalcum Ore | ask\_rise\_watch | 4998 | 8 |
| 610710001 | Orichalcum Ingot | ask\_drop\_watch | 4000 | 10 |
| 610650012 | Asvata Log | ask\_drop\_watch | 4000 | 9 |
| 610610013 | Odyle | ask\_drop\_watch | 6100 | 35 |
| 610512002 | Soft Balaur Meat | ask\_drop\_watch | 4800 | 24 |
| 610660025 | Sapphire Gemstone | ask\_drop\_watch | 4500 | 10 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 11000 | 2 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 1200000 | 3 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 2200 | 2 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650015 | Pure Yggdrasil Log | thin\_listing\_risk | 500 | 2 |

Showing up to 12 of 28 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
