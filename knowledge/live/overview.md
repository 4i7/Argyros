---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-06T09:44:22.071Z"
x-argyros-observed-at: "2026-12-06T08:44:22.071Z"
x-argyros-expired-after: "2026-12-06T11:44:22.071Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b1c3b8f1a0177a361579c87dd97d972f94d1e926a4aea237fc113a3b69a12905"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "4078e05a67657c54a480172b8fda51a6664cf634ce5e8ee69461f0bd1e201fae"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "5098ba04b75033eab8a2138896ea34857e11b7d38b1703906aadeb572d7f4391"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "8cc42d56beb264c9f47f348a0a4ff18bd62cd9e43c000ce942eec72abb34b105"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-06T09:41:26.56801359Z | 2026-12-06T10:41:26.56801359Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-06T08:44:22.071Z. Fetched UTC: 2026-12-06T09:41:27.397489446Z. Reference-only from 2026-12-06T09:44:22.071Z; no immediate purchase advice from 2026-12-06T11:44:22.071Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899992 | 19 | unknown | unknown | 2026-12-06T08:44:22.071Z | listed |
| 610511015 | Wrathful Ego | 4800000 | 28 | unknown | unknown | 2026-12-06T08:44:22.071Z | listed |
| 610511013 | Wrathful Mind | 4439998 | 61 | unknown | unknown | 2026-12-06T08:44:22.071Z | listed |
| 610511014 | Wrathful Will | 3499998 | 50 | unknown | unknown | 2026-12-06T08:44:22.071Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 1166 | 4 |
| 610620015 | Pure Orichalcum Ore | thin\_listing\_risk | 135000 | 4 |
| 610650012 | Asvata Log | thin\_listing\_risk | 6500 | 1 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 50000 | 4 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 209985 | 2 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 1000000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 920000 | 2 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15979 | 4 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 13900 | 1 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
