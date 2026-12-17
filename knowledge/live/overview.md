---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-17T08:44:24.48Z"
x-argyros-observed-at: "2026-12-17T07:44:24.48Z"
x-argyros-expired-after: "2026-12-17T10:44:24.48Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "4171915697825ed01629ebdfbdf6caea7bcdc8fdfefab35c4d6face2cdc8910c"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "8a622ff1301aefac0dec1e9a5784ecca126173739d6d133030155ecdc051da58"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "569566bc835ba3a6ab332d41aa68c45f0068c961777a15ac4fb9a803059d59f9"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "98ab6aabc0c5640aeb47d58b554a57b1485171d36c3daaac0c2d46f125086b5a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-17T08:02:15.006427099Z | 2026-12-17T09:02:15.006427099Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-17T07:44:24.48Z. Fetched UTC: 2026-12-17T08:02:15.729963228Z. Reference-only from 2026-12-17T08:44:24.48Z; no immediate purchase advice from 2026-12-17T10:44:24.48Z. Evaluate against the reader's current clock.

Rows: 91; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 93; accepted: 91; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 64 | unknown | unknown | 2026-12-17T07:44:24.48Z | listed |
| 610511015 | Wrathful Ego | 4000000 | 18 | unknown | unknown | 2026-12-17T07:44:24.48Z | listed |
| 610511013 | Wrathful Mind | 3880000 | 18 | unknown | unknown | 2026-12-17T07:44:24.48Z | listed |
| 610511014 | Wrathful Will | 3400000 | 1 | unknown | unknown | 2026-12-17T07:44:24.48Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 516520001 | Amplify Stone (Heroic) | thin\_listing\_risk | 588000 | 4 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 600000 | 1 |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 595000 | 4 |
| 610511014 | Wrathful Will | thin\_listing\_risk | 3400000 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 125000 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 6600 | 3 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 220000 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 170000 | 3 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 980000 | 2 |
| 610680051 | Raydam | thin\_listing\_risk | 4599 | 2 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
