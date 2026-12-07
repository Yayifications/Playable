# Game import and external sources

Playable needs to populate and maintain its catalog without requiring every game to be entered manually. The proposed direction is managed import: an external API supplies metadata and images, the system normalizes the result and detects duplicates, and an administrator reviews it before publication. Public participants cannot create, suggest, or import games; their catalog contribution is limited to tag proposals on existing games.

The final provider has not been selected. The integration must allow sources to be changed or combined without leaking their formats into Playable's internal model.

Limits and terms research reviewed on December 3, 2026. It must be repeated before contracting or deploying an integration.

## Ways to add games

The administration panel may provide four flows:

1. **Manual creation:** a complete form for games that are absent from external sources.
2. **Assisted import:** search a provider, preview its data, and approve one game.
3. **Batch import:** process a list of external identifiers, a CSV file, or an administrator-defined query.
4. **Controlled update:** retrieve changes for linked games and show a diff before replacing local data.

A future community suggestion may create a review request, but it will not publish a game automatically.

## Import flow

1. The administrator selects a source and searches for games or supplies a list.
2. The backend calls the API with credentials kept out of the browser.
3. A temporary copy of the response and its provenance is retained.
4. A provider adapter maps external fields into the internal model.
5. The system checks for duplicates using external identifiers and similarities in name, date, platform, and edition.
6. The administration panel shows a preview, warnings, and differences from existing records.
7. The administrator approves, corrects, or rejects each item.
8. The API stores the game, its relationships, and the audit record in a transaction.
9. Images are downloaded or referenced only as allowed by the source's terms and licenses.

Batch imports will use PostgreSQL-persisted jobs with states such as `pending`, `processing`, `needs_review`, `approved`, `rejected`, `failed`, and `published`. Redis or another queue system is not required for the first version.

## Normalization and duplicates

Each provider will have an adapter with equivalent operations for search, details, images, and updates when supported. An adapter will never write directly to primary catalog tables.

The first duplicate defense will be a unique constraint on provider and external identifier. Additional matching will use:

- Normalized and alternative names.
- Release date or year.
- Platforms.
- Developer and publisher.
- Version type, edition, remake, or remaster.

An uncertain match will remain under review. The system will not automatically merge editions or similarly named games.

## Data provenance

Playable will retain at least:

- Provider and external identifier.
- Source URL.
- Retrieval date and provider-reported update date.
- Imported fields and a hash of the relevant response.
- Attribution and known usage conditions.
- Administrator who approved the import.
- Change and error history.

Provenance supports updates, attribution compliance, conflict resolution, and content removal if licensing changes.

## Image acquisition

Covers and screenshots require a stricter policy than metadata. Each image record will retain its source, external identifier, attribution, original URL, and known usage conditions.

When the provider permits file retention, the backend may download an image, validate its MIME type and extension, limit bytes and dimensions, reject unsafe files, and create variants in S3-compatible storage. When retention is not allowed, Playable must use an authorized remote URL or require a manual upload with sufficient rights.

An image appearing in an API, Wikipedia, or a public page will not be assumed to be freely reusable. Every Wikimedia Commons file has its own license; a Wikipedia fair-use image is not equivalent to a reusable image.

## Candidate sources

| Source | Possible value | Current conditions and risks |
| --- | --- | --- |
| [IGDB](https://api-docs.igdb.com/) | Broad metadata, covers, screenshots, platforms, companies, and dates | Requires Twitch application credentials and backend requests. It permits local data storage and publishes attribution and commercial-partnership conditions that must be reviewed before launch. |
| [RAWG](https://rawg.io/apidocs) | Large catalog, search, descriptions, dates, platforms, tags, publishers, and screenshots | Requires an API key. Its plans include limits, attribution, backlinks, and commercial conditions that must be reconfirmed when selected. It does not permit redistributing its database as a separate product. |
| [Wikidata](https://www.wikidata.org/wiki/Help:Queries) and Wikimedia Commons | Open identifiers and supplemental metadata; freely licensed images when each file permits it | Wikidata structured data is published under CC0, but game coverage is uneven. Commons requires compliance with each file's license and attribution. |
| [Giant Bomb](https://giantbomb.com/api) | Historically provided game data | Its documentation says game APIs are currently unavailable, so it should not be an initial dependency. |

IGDB appears to be the most direct initial candidate for a technical spike because it permits caching, supplies images, and requires a backend integration that fits the current architecture. RAWG should be tested in parallel to compare coverage, quality, cost, and attribution. This is an evaluation hypothesis, not a final selection.

## IGDB limits and conditions

The current official documentation states:

- A limit of **4 requests per second**; exceeding it returns `429 Too Many Requests`.
- Up to **8 open requests at once**.
- A normal limit of up to **500 records per request**.
- Multi-Query can group up to **10 queries** in one request.
- A confidential Twitch application and OAuth2 `client_credentials` are required.
- An access token lasts **60 days**, and an application may have up to **25 active tokens**. Playable must reuse and renew one shared token instead of creating one per request.
- Browser requests are unsupported because of CORS and token-exposure risk.
- Webhooks can report creates, updates, and deletes, reducing polling.
- Daily CSV dumps exist but are restricted to Data Partners.

IGDB permits local storage and caching and says it prefers applications to serve their own copy to users. It also says retrieved data may be retained after a partnership ends. Commercial use requires contacting its partner program, and visible attribution is expected.

Permission to rehost and redistribute covers or screenshots must be confirmed explicitly during that agreement. The presence of image URLs and transformations will not be treated as unlimited permission to copy files.

## RAWG limits and conditions

Official pages publish these quotas:

| Plan | Monthly requests | Approximate average over 30 days |
| --- | ---: | ---: |
| Free | 20,000 | 667 per day or 28 per hour |
| Business | 50,000 | 1,667 per day or 69 per hour |
| Enterprise | 1,000,000 | 33,333 per day or 1,389 per hour |

The Business plan is listed at **USD 149 per month**. Every request requires an API key. RAWG does not publish an official per-second limit on the pages reviewed, so Playable must assume an additional limit may exist, use conservative concurrency, and handle `429` responses.

RAWG requires attribution and backlinks on pages using its data or images and prohibits redistribution or cloning of its database. Game details include an update timestamp that can support incremental synchronization, while screenshots and other resources may require additional requests.

An inconsistency prevents selecting RAWG without written confirmation: the plan page describes Free as non-commercial, while the API-specific terms say it may be commercial within 20,000 monthly requests and while the project remains below 100,000 monthly active users or 500,000 page views. The general site terms also contain broader restrictions. Before storing RAWG metadata or images, Playable will request written confirmation about:

- Applicable commercial use.
- Permitted cache persistence and duration.
- Image rehosting and transformation.
- Exact attribution and backlink requirements.
- Consequences of cancelling or changing plans.

## Required cache strategy

User visits will never call IGDB or RAWG. PostgreSQL will be Playable's read source, and external APIs will participate only in controlled imports and synchronization jobs.

```text
IGDB or RAWG
     │
     ▼
Rate-limited backend adapter
     │
     ├── snapshot and provenance
     ├── normalization and deduplication
     └── administrative review
              │
              ▼
      PostgreSQL and image storage
              │
              ▼
       Playable API ──► users
```

The implementation must include:

- Normalized data and `fetched_at`, `source_updated_at`, and `next_refresh_at` timestamps.
- A JSON snapshot of the relevant response for auditing and reprocessing, subject to provider terms.
- A single in-flight job per provider and identifier to prevent cache stampedes.
- A central API rate limiter, retries with backoff and jitter, `Retry-After` support, and a circuit breaker.
- Daily and monthly provider counters with alerts before quota exhaustion.
- Batch imports, selection of only required fields, and IGDB Multi-Query when it reduces requests.
- Priority refreshes for unreleased and recently released games; older games may refresh far less frequently.
- Manual refresh from the administration panel and IGDB webhooks where appropriate.
- Local responses even when a provider is down or its quota is exhausted.

For IGDB, the proposed initial internal limit is **3 requests per second** and **4 concurrent requests**, leaving headroom under its published limits. RAWG will also have an internal monthly budget below the contracted plan; for example, part of the quota will remain reserved for manual operations, and nonessential synchronization will stop before the maximum is reached.

Images will use versioned URLs and long-lived caching only when the license and agreement permit it. Without storage permission, Playable will keep an authorized reference and a local failure placeholder, without turning a page load into a metadata API call.

## Proposed technical design

The modular monolith will add an import module with:

- Provider adapters.
- Use cases for search, preview, single import, batch import, and update.
- `external_game_sources`, `import_jobs`, `import_items`, and audit tables.
- Idempotent processing with limited retries and provider rate-limit compliance.
- An administration panel for reviewing differences and failures.
- An allowlist of external hosts to reduce SSRF risk.
- Credentials stored in environment variables or a secret manager.

The external API will never be called directly from the browser, and its credentials will never be exposed in public JavaScript.

### IGDB spike status

The IGDB adapter and bootstrap command are implemented. They authenticate with Twitch application credentials, reuse the token until it approaches expiration, renew it after a `401`, and limit requests to three per second. The approved load completed 5,000 published games: 1,522 recent titles from 2023 onward, 2,425 classics released before 2016, and 1,053 from the period between them. The catalog contains 10,710 alternative names and 14,784 referenced screenshots.

Jobs are recorded in `catalog_import_jobs`; `game_sources` preserves the external ID, URL, checksum, retrieval time, and JSON snapshot. Execution is idempotent by `provider + external_id`, continues until a total target is reached, and `catalog_import_requests` stores measurements for every external page. Publication requires the explicit `--publish` flag; the `playable-catalog-bootstrap` command does not run at application startup or deployment.

The `playable-catalog-sync-worker` command implements incremental synchronization of recent releases. By default, it checks the last 30 days every day, up to 1,000 candidates, at 04:00 UTC. Every request uses the same audited metrics as the bootstrap. New results remain public-invisible drafts, and known drafts may be refreshed idempotently. When an IGDB ID already belongs to a published game, the worker skips it without changing metadata or status. A partial index prevents concurrent synchronizations; the worker does not repeat a completed job on the same UTC day, recovers abandoned jobs, and retries transient failures one hour later.

The `playable-catalog-export` and `playable-catalog-import` commands transport the approved catalog to production without copying the complete database. Version 1 of the JSON contains `games`, `game_sources`, `game_aliases`, `game_images`, referenced platforms, and `game_platforms`. It selects only published games that have provenance. The ordered file has a reproducible SHA-256, and import supports `-dry-run`, validates the complete document, and rejects metadata conflicts inside one transaction. It does not include `users`, identities, recommendations, community tags, proposals, votes, reports, `catalog_import_jobs`, or `catalog_import_requests`.

Administrative preview and approval, per-item retries, quota budgeting and alerts, owned image storage, and final confirmation of image usage terms remain pending. The agreed queue, review actions, and audit trail are specified in [Playable administration](administration.md).

## Technical spike before provider selection

The IGDB and RAWG evaluation should import a sample containing recent, older, independent, multiplatform, and similarly named edition-based games. It will compare:

- Coverage and accuracy of the fields Playable uses.
- Cover and screenshot quality and availability.
- Ability to distinguish editions, remakes, and remasters.
- Support for detecting updates.
- Limits, cost, attribution, and storage rights.
- Latency, stability, and developer experience.

The final selection will be recorded in both architecture documents and `AGENTS.md` before a permanent dependency is built.

Before selection, written confirmation will be requested from both providers regarding commercial use, attribution, metadata and image persistence, and any limits that are not publicly documented.
