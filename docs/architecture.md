# Architecture and rollout

## Boundaries

Source adapter -> validated observation -> immutable archive and latest pointer -> deterministic analysis -> ChatGPT reader. Operational state is separate from observation state. A successful HTTP request is not necessarily a fresh observation. An empty or incomplete page is rejected, and an older observation cannot overwrite the latest accepted data. Data rows with other capture times are retained but excluded from current watch signals.

The fixed source request is a materials list (limit 1000, window 1h). Pagination is intentionally fail-closed rather than silently dropping rows; if coverage expands beyond the limit, plan staggered collection with explicit per-page timestamps and no more than one request per hour until upstream limits are established.

## Acceptance and expansion

1. CI on the exact proposed commit: unit tests, race tests, vet and build. Tests use local HTTP fixtures, not upstream requests.
2. On main, verify one live GitHub-hosted request. Inspect status.json and latest.json (if present), confirm region mapping, HTTP status, capture freshness and row count. Verify the data commit succeeded. Never interpret a failed probe as a successful rollout.
3. Observe multiple scheduled runs: rate guard, monotonic observations, distinct time points, no duplicate archives, failure persistence and recovery. GitHub scheduling is best effort, not an SLA.
4. Validate the implemented 1h/6h/24h/3d/7d/14d/28d historical summaries as observations accumulate; sample counts and endpoints show coverage, not guaranteed complete history. Add volatility and explicit gap metrics when enough data exists. Do not infer sales from disappearing listings.
5. Add separate verified source adapters for World Market and crafting. Map market IDs from source tables; pool medians are not World Market asks. Validate recipe/proc inputs and tradeability. Use actual cumulative depth for quantity recommendations, and distinguish rolling 28-day stats from individual sales.
6. Wire ChatGPT hourly monitoring to GitHub status/latest/report after successful live acceptance; suppress unchanged or expired observations and repeated failures. Do not send daily duplicate reports.

The code and data currently share main for straightforward access by a read-only GitHub consumer. Data-only commits do not trigger CI or collection. Git history provides provenance; reassess history retention, compression or a separate data branch as volume increases. Do not force-push data. If publishing derived observations is not permitted by the source, move storage to an authorized private destination before further collection.

No external packages or database are necessary for the current volume; add them when a demonstrated need arises. No paid service, game client interaction, authentication or local PC dependency.
