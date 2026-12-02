# Argyros

Automated market intelligence for AION2, featuring hourly price collection, historical analysis, crafting profitability, and arbitrage opportunity detection.

## Current scope

Go collector for the public Aion2.exchange API. The verified market mapping is Asia (AS), Asmodian, Marchutan: API server ID 12505, game key 2505. Currency: Kinah. The upstream specification is https://aion2.exchange/api/openapi.json and server mapping is https://aion2.exchange/api/servers.

The implementation currently collects the materials section, archives normalized hourly observations and produces deterministic watch signals. It does not place orders or claim executable arbitrage. World-market prices, actual depth, transactions and complete crafting recipes remain unverified and are not synthesized. The source has previously returned empty depth/volume responses for this market. GitHub-hosted live access is an acceptance gate, not an assumed capability.

## Run

Requires Go 1.23 or newer; CI uses Go 1.26.
 
    go test ./...
    go vet ./...
    go run ./cmd/argyros

The default data directory is data/asia-marchutan-asmodian/. Use -data for a separate local directory. Do not run concurrent writers against the same directory.

The Collect market workflow runs at minute 30 UTC of every hour, manually on main, and once when its workflow definition is merged. GitHub schedules can be delayed. The program performs one GET, with 30-second timeout, no redirect following or application retries, and a persistent one-hour minimum interval plus Retry-After. Failed requests back off for at least 2 hours, 6 hours for 403/429 or repeated failures, and 24 hours after four consecutive failures. Do not circumvent upstream limits. If GitHub-hosted access is blocked, stop and investigate, rather than rotate identities or proxies. The workflow serializes its runs; a lost runner or rejected push can lose the persisted attempt marker, so do not manually retry immediately after such failures.

## Durable contract for readers

- data/asia-marchutan-asmodian/status.json: last attempt, outcome, HTTP status, next allowed time, and last known observation; a failed attempt does not imply unchanged market prices.
- data/asia-marchutan-asmodian/latest.json: last accepted market observation, observed_at and fetched_at in UTC; convert to JST for display. Each item retains its own captured_at. Missing values remain null. Unit and average prices accept decimal numbers, including fractional per-unit asks; quantity counts remain integers.
- data/asia-marchutan-asmodian/history/YYYY-MM-DD/*.json: immutable observation files keyed by actual UTC capture time; no synthetic backfill.
- data/asia-marchutan-asmodian/report.json: deterministic watch signals derived from latest accepted snapshot. Recompute freshness from observed_at and current time when reading; report generation time does not refresh prices.

- data/asia-marchutan-asmodian/history-summary.json: 1h/6h/24h/3d/7d/14d/28d observed asking-price statistics, with actual sample counts, bounds, median, quartiles, endpoint times and listing counts. Missing windows stay null; the archive begins at the first accepted collection.

No observation files are seeded with invented or previously transcribed prices. Treat an absent file as no accepted observation. No individual holdings, character strategy or credentials belong in this public repository. MIT applies to original code; source observations are attributed and not relicensed by this project.

## Analysis rules

Minimum asks are not sales. Listing count is not units available or units sold. A thin book (fewer than five listings) is flagged rather than treated as a reliable market price. An 8% one-hour move with adequate listing count is a watch signal, not a buy recommendation. One-hour comparisons require an actual 45–75 minute basis. An observation older than one hour is reference-only and older than three hours is expired for immediate purchase advice. The illustrative target for 10% ROI assumes 10% server sale tax and 2% registration fee, with capital including registration fee. Real fees, rounding and fill probability must be validated before use. No trade is executed.

See [architecture and rollout](docs/architecture.md) for the remaining acceptance gates.
