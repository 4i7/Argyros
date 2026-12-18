---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T22:44:23.206Z"
x-argyros-observed-at: "2026-12-18T21:44:23.206Z"
x-argyros-expired-after: "2026-12-19T00:44:23.206Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "5e471b5764d7ddf1e87fe21fca58255687da98e375925f6ff8a6d573af296ff7"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "04935b5f6d89c38507eba4314ebb55c1fd3354deb735f6af77dcc58a81b3d841"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "f6ba1038eee3ab9fa1c746d58abbb6b52a935e9e0653e36490f7b43da8224e53"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "6e3aa58614047481cc23b8ba70a29569ef926d46f7a599a9a4bf0e2e669d1cd0"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T22:02:28.047801164Z | 2026-12-18T23:02:28.047801164Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T21:44:23.206Z. Fetched UTC: 2026-12-18T22:02:29.290237178Z. Reference-only from 2026-12-18T22:44:23.206Z; no immediate purchase advice from 2026-12-19T00:44:23.206Z. Evaluate against the reader's current clock.

Rows: 92; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899999 | 54 | 0 | 3599 | 2026-12-18T21:44:23.206Z | listed |
| 610511015 | Wrathful Ego | 3880000 | 46 | -0.5127439841620391 | 3599 | 2026-12-18T21:44:23.206Z | listed |
| 610511013 | Wrathful Mind | 3119999 | 43 | 0 | 3599 | 2026-12-18T21:44:23.206Z | listed |
| 610511014 | Wrathful Will | 3444444 | 30 | -1.5591883395255788 | 3599 | 2026-12-18T21:44:23.206Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | ask\_rise\_watch | 880000 | 10 |
| 610680050 | Ohkra | ask\_rise\_watch | 5000 | 10 |
| 610680051 | Raydam | ask\_rise\_watch | 4300 | 6 |
| 610680049 | Morfa | ask\_rise\_watch | 4500 | 5 |
| 602460005 | Sealed Kromede Wings | ask\_drop\_watch | 444444 | 28 |
| 610660025 | Sapphire Gemstone | ask\_drop\_watch | 5000 | 20 |
| 610720011 | Strong Leather | thin\_listing\_risk | 17000 | 4 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 1000000 | 4 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 577777 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49799998 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 950000 | 4 |

Showing up to 12 of 27 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
