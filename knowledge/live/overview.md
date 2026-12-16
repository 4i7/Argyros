---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T22:44:26.586Z"
x-argyros-observed-at: "2026-12-16T21:44:26.586Z"
x-argyros-expired-after: "2026-12-17T00:44:26.586Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c12d1c429c559ac50b46f819082e478bd9b1912d62cee005acc1a90acffaee60"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "34179d40c02ec154ca4c8ee26023de5a712dc5d3ce30e480d85680ad00c442a3"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "31b96b26db16cf3fa1a04b19d5f61561bfb56267b4c46ab2374d60ee80241723"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "b579e4da7f560c054e3aec0984204d5ce072a1a8ba8229e3581394043c7fce1e"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T22:15:34.651609541Z | 2026-12-16T23:15:34.651609541Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T21:44:26.586Z. Fetched UTC: 2026-12-16T22:15:36.324419882Z. Reference-only from 2026-12-16T22:44:26.586Z; no immediate purchase advice from 2026-12-17T00:44:26.586Z. Evaluate against the reader's current clock.

Rows: 91; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 93; accepted: 91; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 33 | unknown | unknown | 2026-12-16T21:44:26.586Z | listed |
| 610511015 | Wrathful Ego | 4490000 | 7 | unknown | unknown | 2026-12-16T21:44:26.586Z | listed |
| 610511013 | Wrathful Mind | 3400000 | 23 | unknown | unknown | 2026-12-16T21:44:26.586Z | listed |
| 610511014 | Wrathful Will | 3158999 | 2 | unknown | unknown | 2026-12-16T21:44:26.586Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 1000000 | 4 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 1400000 | 1 |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 666666 | 2 |
| 610511014 | Wrathful Will | thin\_listing\_risk | 3158999 | 2 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 339998 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 950000 | 2 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 7800 | 1 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 178000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 160000 | 3 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 990000 | 2 |
| 610680050 | Ohkra | thin\_listing\_risk | 5299 | 3 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
