---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-21T23:44:27.903Z"
x-argyros-observed-at: "2026-12-21T22:44:27.903Z"
x-argyros-expired-after: "2026-12-22T01:44:27.903Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "a1f43a955fdf997a4abc378fa44b323d04bf1c7f149e341f46f709c8ce9aabc0"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "9ee3a5a580203b19d166ec4bea4f5c130822f335ddae4f5c4a344f56d9bcc9ec"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "7546687beec64cdc2d7ecdeb935003eb46dc1a656ae61a11b7190cfe2a6de60b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "8722f96c2007592b582adfbfd8c2dfe7ccb9706779a0d7bdd9fc08cbe4d3f030"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-21T23:02:45.601595559Z | 2026-12-22T00:02:45.601595559Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-21T22:44:27.903Z. Fetched UTC: 2026-12-21T23:02:47.143488703Z. Reference-only from 2026-12-21T23:44:27.903Z; no immediate purchase advice from 2026-12-22T01:44:27.903Z. Evaluate against the reader's current clock.

Rows: 92; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 859000 | 88 | unknown | unknown | 2026-12-21T22:44:27.903Z | listed |
| 610511015 | Wrathful Ego | 3249999 | 51 | unknown | unknown | 2026-12-21T22:44:27.903Z | listed |
| 610511013 | Wrathful Mind | 2739998 | 33 | unknown | unknown | 2026-12-21T22:44:27.903Z | listed |
| 610511014 | Wrathful Will | 3000000 | 23 | unknown | unknown | 2026-12-21T22:44:27.903Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530011 | Raw Leather | thin\_listing\_risk | 8885 | 2 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 1993 | 3 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2496 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 200000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 190000 | 4 |
| 610670043 | Azpha | thin\_listing\_risk | 6680 | 2 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 2 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15999 | 3 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 15500 | 4 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 100000 | 1 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
