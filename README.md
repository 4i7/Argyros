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

## Knowledge layer (OKF v0.3)

Start at [index.md](index.md), then [knowledge/live/overview.md](knowledge/live/overview.md) and the [reader contract](knowledge/reader-contract.md). The repository root is the OKF bundle root so the numerical JSON remains an in-bundle asset, with no duplicated source archive. The [OKF specification](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md) is the format reference. Curated knowledge lives in knowledge/ and generated projections in knowledge/live/. The generator uses only canonical local files, deterministic ordering and SHA-256 source digests, and never contacts the market. It publishes a useful no-observation state if data has not yet been accepted. A failed collection still updates the operational brief, without making old prices fresh. If generation fails, only the canonical collection state is persisted; consumers must check the manifest against the same commit and fall back to JSON if mismatched.

    go run ./cmd/argyros-knowledge
    go run ./cmd/argyros-knowledge -check

The generated brief is for progressive disclosure, not a second authority. All timestamps are UTC; use JST when presenting results. No independently verified or attested claim is made just because a projection is generated. Do not edit generated pages. Git records changes; knowledge/log.md records semantic changes to curated knowledge rather than each poll.

## Public website

[Argyros market dashboard](https://4i7.github.io/Argyros/) is the Japanese HTML view for general readers. The Go generator renders market status, priority materials, searchable materials, per-item statistics, and public AI analysis history without external JavaScript dependencies. The repository remains the source of truth. Pages deployment reads main after collection completion (including failures) and after ordinary main pushes, including analysis reports. Publication is distinct from data capture. The [AI report contract](intelligence/README.md) defines a privacy-safe immutable per-hour archive. No report is fabricated for an unexecuted hour.

    go run ./cmd/argyros-site -out _site

The browser evaluates freshness against observation time; offline or delayed deployments must not be mistaken for current prices.

### Collection recovery and supplemental display

The hourly AI archive commit also triggers Collect market as a redundant wake-up path if GitHub's cron does not fire. Both triggers share the existing serial workflow and persistent request interval/backoff, so they do not authorize another request inside the interval. AI-only pushes publish via collection completion rather than an additional independent Pages build. The public view separates supplemental rounded HTML asks from API observations and keeps the latest substantive analysis visible alongside quiet hourly checks. A browser-side warning marks overdue collection attempts. The initial supplemental reference is a directly checked historical Kinah Ledger snapshot, not an API observation or a current recommendation.

### Row validation and coverage

API page envelope and market identity remain fail-closed. Individual malformed rows are excluded with bounded index/key/reason diagnostics; all duplicate-key rows are excluded rather than arbitrarily choosing a winner. A missing/null listing flag is not an identity error: a timestamped listing count establishes presence/absence when available, with listed_basis recorded; otherwise state stays unknown. Valid observed rows survive neighboring errors. Coverage is explicit in latest.json, report.json, OKF and HTML. An entirely unobserved response still fails; unknown rows cannot advance the market clock. Existing persisted backoff remains in force.

### Reliable wake-up and bilingual item display

See [wake-up contract](ops/README.md). Cron checks eligibility every 15 minutes and the AI can request one wake before analysis; the durable minimum one-hour interval remains unchanged. AI report pushes publish directly without starting another collection. The dashboard separates the AI's observation from the latest API observation and warns when they differ. Item labels are resolved by ID from [the name catalog](data/localization/README.md). Unknown Japanese names remain visibly unverified English. The language control affects names, not the Japanese site interface. No extra market API calls are made for localization.

The initial item-name catalog covers 87 of 87 accepted item IDs. Name sources are linked on item pages; coverage is recalculated against each latest snapshot. No-op wakeups skip collection tests and Pages generation/deployment.
