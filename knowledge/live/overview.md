---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-04T18:10:50.966Z"
x-argyros-observed-at: "2026-12-04T17:10:50.966Z"
x-argyros-expired-after: "2026-12-04T20:10:50.966Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "3419d50a6f667ce732024af93f93a5f1be388d1eed0beef7c81bab8469f0311b"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "76a3a2721b3c47d20f9ce91e591eb0c286597c9a1a8a7da189596dac0ca9731c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "9777a18212f892b32c84425ed85ad58900db19b82395041dfbcdfb0a5adcfbac"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "f4cc7432c151eedd6c893ad61d7755043c000d57891df2b0dcb1187ed3ff3d37"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-04T18:10:34.634327592Z | 2026-12-04T19:10:34.634327592Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-04T17:10:50.966Z. Fetched UTC: 2026-12-04T18:10:35.725992996Z. Reference-only from 2026-12-04T18:10:50.966Z; no immediate purchase advice from 2026-12-04T20:10:50.966Z. Evaluate against the reader's current clock.

Rows: 87; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 933332 | 36 | 3.7035555555555555 | 3598 | 2026-12-04T17:10:50.966Z | listed |
| 610511015 | Wrathful Ego | 4800000 | 43 | -1.0309074290530782 | 3598 | 2026-12-04T17:10:50.966Z | listed |
| 610511013 | Wrathful Mind | 4111111 | 83 | -0.6972502504240966 | 3598 | 2026-12-04T17:10:50.966Z | listed |
| 610511014 | Wrathful Will | 3890000 | 49 | 0 | 3598 | 2026-12-04T17:10:50.966Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660031 | Pure Sapphire Gemstone | ask\_drop\_watch | 170000 | 10 |
| 610660036 | Radiant Ruby Gemstone | ask\_rise\_watch | 1149000 | 8 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 130000 | 11 |
| 602460003 | Sealed Ancient Aullaeu Wings | ask\_rise\_watch | 305000 | 37 |
| 602460001 | Sealed Black Fragment Wings | ask\_drop\_watch | 285000 | 18 |
| 602460004 | Sealed Forest Spirit Wings | ask\_drop\_watch | 256666 | 31 |
| 610530011 | Raw Leather | ask\_rise\_watch | 10000 | 9 |
| 610650014 | Fine Asvata Log | ask\_rise\_watch | 11110 | 9 |
| 610680050 | Ohkra | ask\_rise\_watch | 4899 | 5 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 13999 | 2 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 1500 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 6000 | 1 |

Showing up to 12 of 36 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
