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

The code and data currently share main for straightforward access by a read-only GitHub consumer. Observation and generated-data commits do not trigger CI or collection; localization catalog changes trigger CI. Explicit wake-only commits trigger collection eligibility checks, not CI. Git history provides provenance; reassess history retention, compression or a separate data branch as volume increases. Do not force-push data. If publishing derived observations is not permitted by the source, move storage to an authorized private destination before further collection.

No external packages or database are necessary for the current volume; add them when a demonstrated need arises. No paid service, game client interaction, authentication or local PC dependency.

## Knowledge projection

The root index declares OKF 0.3. Curated concepts explain source semantics, market identity, analysis assumptions and evidence gaps. A separate offline Go command generates a bounded overview, compact catalog and four stable priority-item concepts. It checks market identity, status/snapshot alignment and derived report timestamps; missing values remain explicit. The manifest hashes the exact canonical JSON inputs (null means absent). Expiry dates derive from actual observation, not the projection run. Generation and comparison run before staging knowledge in the collection commit. Canonical data is still committed if projection fails; old projections must not be used without checking source identity/digests. No added API requests, new service or personal data. Initial generated pages appear after the first projection run, including during collection backoff.

## Public presentation

The website is a static HTML projection built from canonical local data at an exact main checkout. It deliberately separates collector attempt, source observation, AI analysis and deployment. A workflow_run trigger is required because GITHUB_TOKEN data pushes do not trigger ordinary push workflows. AI report pushes also rebuild the site. The builder refuses inconsistent market identities, omits misaligned derived reports and uses escaped html/template output. No browser calls to market APIs. AI reports are immutable by UTC slot, not stored in mutable market data. Collection commits rebase once if an unrelated report advances main; conflicts fail rather than forcing history or refetching the source.

The collector's schedule is best effort, so explicit pre-analysis wake requests also wake the same collector. The durable guard remains authoritative; no manual bypass. Pages rebuilds after persisted collection attempts and independently after AI report pushes. Supplemental reference prices are typed, timestamped and displayed separately; they never enter primary history or profit calculations.

Row-level decoding distinguishes complete response envelope from incomplete row coverage. Duplicate IDs are rejected as a group even if one row has invalid fields; the accepted subset retains explicit rejection reasons, listing-state provenance and unknown counts. No unknown state advances observed_at or creates a signal. Do not infer market-wide coverage from accepted row counts.

The AI report is no longer a collection trigger. Independent hourly wake requests precede analysis when due; redundant cron checks use the same durable guard. See ops/README.md. Both observations and analysis remain separately timestamped. Localization is a separate ID-keyed projection; no canonical price history is modified. Price-movement signals precede thin-book hazards in the compact OKF overview and HTML.

The Pages completion trigger examines the collector persistence step and skips the build for ineligible wakeups; the preflight uses the same Go rate guard as collection. The localization catalog preserves a source URL per item ID and explicit unverified fallback; the view never modifies archive records.
