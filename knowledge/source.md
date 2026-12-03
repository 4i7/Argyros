---
type: API Endpoint
title: Aion2.exchange materials feed
description: Public read-only source of asking prices and optional sales aggregates.
resource: "https://aion2.exchange/api/items?server=12505&section=materials&limit=1000&window=1h"
status: stable
tags: [source, api]
sources:
  - resource: "https://aion2.exchange/api/openapi.json"
  - resource: /internal/market/market.go
  - resource: /docs/architecture.md
---

# Schema

| Field | Meaning |
| --- | --- |
| item_key | Stable numeric item identity |
| price | Minimum observed unit ask, possibly fractional |
| listings | Number of listings, not units |
| captured_at | Actual upstream row observation time |
| listed | Whether the row reports a listed item |
| change_pct | Upstream change for the requested comparison window |
| change_basis_seconds | Actual comparison interval |
| units_sold | Rolling sales aggregate, if available, not per-hour trades |
| sold_avg_price | Aggregate sale price, if available |
| stats_fetched_at | Statistics fetch timestamp, separate from ask time |

The collector uses one explicit GET, no redirects or application retries, with a persistent request interval and failure backoff. Do not bypass these controls. Prior browser validation showed roughly hourly samples; a ten-minute bucket did not imply ten-minute observations. Empty depth and volume responses were observed during initial validation; recheck separately only when a justified collection path is available.

[Market identity](market.md) · [Reader contract](reader-contract.md) · [Live market](live/overview.md)
