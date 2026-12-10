---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-10T13:44:23.21Z"
x-argyros-observed-at: "2026-12-10T12:44:23.21Z"
x-argyros-expired-after: "2026-12-10T15:44:23.21Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "afd2b01b3c83c8aeb5544605ae3f604901b456123041111c6c2f304d1eb9b0fd"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "6bc646e56e6ec4eaa150fc0bc76c2d729a40dca05ca62aa66690128abff1cc5f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "702be7f67b702dad2bf5e1816bd7219f03b9aa54aea9b1713925b52a116ab42a"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "bbd89d2427694c699aca4f721136fef24c5285db7e421389e578ba50b1a05e01"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-10T13:02:34.898202018Z | 2026-12-10T14:02:34.898202018Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-10T12:44:23.21Z. Fetched UTC: 2026-12-10T13:02:35.957935241Z. Reference-only from 2026-12-10T13:44:23.21Z; no immediate purchase advice from 2026-12-10T15:44:23.21Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 869996 | 30 | unknown | unknown | 2026-12-10T12:44:23.21Z | listed |
| 610511015 | Wrathful Ego | 4780000 | 65 | unknown | unknown | 2026-12-10T12:44:23.21Z | listed |
| 610511013 | Wrathful Mind | 4444443 | 78 | unknown | unknown | 2026-12-10T12:44:23.21Z | listed |
| 610511014 | Wrathful Will | 3590000 | 53 | unknown | unknown | 2026-12-10T12:44:23.21Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530011 | Raw Leather | thin\_listing\_risk | 6999 | 4 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 488 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 149996 | 3 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 2600000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 4800 | 4 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 8000 | 4 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 5500 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 49997 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 250 | 4 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 4000 | 3 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
