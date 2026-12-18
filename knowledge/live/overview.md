---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T17:44:22.188Z"
x-argyros-observed-at: "2026-12-18T16:44:22.188Z"
x-argyros-expired-after: "2026-12-18T19:44:22.188Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "720f614cf2382720ff697974c4e7e6327981b509c08040a79514c1cf0f0b2f54"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "ba3de624f0856daa258a266237c2ae412b6f73569a872b509137f6d628cebef4"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "61e0af388b6b202ac36204b0775c7c32af80413b8c2c0a9bd10d46c44366ec4e"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "75e9ab10819fb2a2c964e3fd43e223f4d13fb76c9b3f8ce03ed9525873a84322"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T17:03:20.797116564Z | 2026-12-18T18:03:20.797116564Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T16:44:22.188Z. Fetched UTC: 2026-12-18T17:03:22.009118636Z. Reference-only from 2026-12-18T17:44:22.188Z; no immediate purchase advice from 2026-12-18T19:44:22.188Z. Evaluate against the reader's current clock.

Rows: 92; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 966666 | 20 | 7.407452674947416 | 3598 | 2026-12-18T16:44:22.188Z | listed |
| 610511015 | Wrathful Ego | 3899998 | 48 | 0.0025128849457678403 | 3598 | 2026-12-18T16:44:22.188Z | listed |
| 610511013 | Wrathful Mind | 3119998 | 44 | 2.1090440198261855 | 3598 | 2026-12-18T16:44:22.188Z | listed |
| 610511014 | Wrathful Will | 3300000 | 29 | 3.125 | 3598 | 2026-12-18T16:44:22.188Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650012 | Asvata Log | ask\_drop\_watch | 5000 | 8 |
| 610650016 | Pure Asvata Log | ask\_drop\_watch | 200000 | 8 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 160000 | 18 |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 50555 | 12 |
| 610680051 | Raydam | ask\_drop\_watch | 3888 | 7 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 1300000 | 1 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 4000 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49799998 | 2 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 599000 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610670043 | Azpha | thin\_listing\_risk | 7000 | 3 |
| 610670044 | Calendula | thin\_listing\_risk | 4490 | 1 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
