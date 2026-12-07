# Playable Project Instructions

## Product direction

Playable is a simple community driven video game recommendation site. The central action on every game page is choosing **Playable** or **Unplayable**. The selection is saved per anonymous participation identity and game and may be changed later. Public user accounts, registration, profiles, and authentication are out of scope.

Do not introduce stars, numeric scores, ten point scales, or other visible rating systems. Internal counts and aggregates may support rankings, filters, and recommendations, but the product recommendation shown to users remains binary.

The home dashboard includes recent recommendation activity, Top 10 Playable, Top 10 Unplayable, and the ten most interacted games in the current UTC calendar month. A ranking interaction is a new binary recommendation or an actual change between Playable and Unplayable; repeating the same saved choice does not create another interaction. Rankings expose the current binary verdict, never a numeric score.

Each game includes a name, cover, gallery images, description, release date, developer, publisher, supported platforms or devices, and community confirmed tags describing genres, mechanics, and characteristics.

Users may propose a tag for a game. The proposing identity starts with one approval. Each anonymous identity may approve (`+1`), oppose (`+1` in the opposition count), or return to neutral. The tag becomes community confirmed when approvals minus oppositions is greater than `5`. Its existing votes continue counting after confirmation. A confirmed tag is removed when oppositions become greater than approvals. A pending proposal is deleted when opposition becomes the majority or when it reaches 14 days without confirmation. Public tag text is restricted to short mechanic-like names, and three unique spoiler or inappropriate-content reports hide a pending proposal for review.

Public users cannot create, submit, or import games. Games are created manually or imported individually or in batches only through an authorized administrative workflow.

The initial administrator is a small private quality-control and operations role, not a public account system or general CMS. Its first screens are the pending-draft queue, game review, and import/worker status. It may correct, approve, reject, keep pending, or mark duplicate catalog candidates; moderate hidden tag proposals and blocked terms; and remove games from public view without silently deleting participation history. Important actions are audited. Administrative authentication remains separate from anonymous participation and its provider is still a pending decision.

Every game should support a shareable visual card that combines a game cover or screenshot with the current community verdict. Sharing targets include Instagram, TikTok, and other social platforms. The card and link preview must preserve the binary **Playable** or **Unplayable** language and must not introduce a numeric score.

Games may be created manually or imported individually or in batches by an administrator from external providers. External results must be normalized, deduplicated, previewed, and approved before publication. Preserve provenance, attribution, and known image usage conditions.

## Agreed architecture

Use a modular monolith with:

- Next.js App Router, React, TypeScript, and Tailwind CSS for the web application.
- Go and Gin for the REST API.
- OpenAPI for the API contract.
- PostgreSQL as the primary database.
- pgx and sqlc for database access.
- Goose for versioned database migrations.
- PostgreSQL Full Text Search and pg_trgm for initial search.
- S3 compatible object storage for covers, screenshots, and persisted share cards when needed.
- Docker Compose for local services.
- GitHub Actions for continuous integration.
- go test, Vitest, and Playwright for tests.

Do not add microservices, GraphQL, Redis, Elasticsearch, Kafka, Kubernetes, or machine learning without a documented requirement and an explicit project decision.

## Architecture rules

- Keep business rules in the Go API. The frontend must not write directly to PostgreSQL.
- Organize the Go application by product capability rather than as one large shared package.
- Use database constraints as well as application validation for important invariants.
- Store one recommendation per participation identity and game using a unique database constraint.
- Use a random identifier in a signed, `HttpOnly`, `Secure`, and `SameSite` cookie for public participation. Do not add public user accounts without a new explicit product decision.
- Treat anonymous identity as separate from abuse prevention. Neither a cookie, IP address, nor device signal proves one unique person.
- Record the approximate connection country at the time of each real recommendation or tag-vote change when a trusted deployment edge provides it. Store only the normalized two-letter country code, never the source IP. Treat VPN/proxy exit location as the observed country, preserve unknown for unavailable or historical locations, and do not overwrite attribution when the saved choice is repeated unchanged.
- Keep geographic analytics in the backlog while data accumulates. Do not expose country filters, rankings, exclusions, cohorts, or administrative geographic reports until there is an explicit product decision that the sample is sufficient and minimum privacy/quality thresholds have been agreed.
- Protect write endpoints with layered rate limits and infrastructure controls. Use challenges selectively and validate their tokens on the server.
- Keep IP addresses and browser fingerprints out of the core identity model.
- Generate shareable cards from backend-owned verdict data and provide download or copy fallbacks when native sharing is unavailable.
- Isolate external game providers behind backend adapters. Never expose provider credentials to the browser or couple the domain model to one provider's response shape.
- Make imports idempotent and auditable. Store provider identifiers, source URLs, retrieval timestamps, attribution, and approval history.
- Bootstrap production with a reviewed catalog-only export containing normalized game metadata and provider provenance. Never copy the complete development database, public participation data, votes, recommendations, proposals, or test records into production.
- Application deployments must run schema migrations but must not redownload or rebuild the complete game catalog. After the production bootstrap, add and refresh game metadata through incremental administrative imports or synchronization.
- The current IGDB recent-catalog worker runs at most once per UTC day, stages newly discovered recent games as drafts, and never publishes, demotes, or overwrites an already published game. Publication remains an explicit administrative action.
- Do not publish imported games automatically without an explicit future decision. An administrator reviews single and batch imports.
- Do not assume an externally accessible cover or screenshot may be copied. Follow provider terms and per-image licenses.
- Never call a game metadata provider in the user-facing read path. Serve catalog pages from Playable's PostgreSQL data even when a provider is unavailable or its quota is exhausted.
- Centralize provider rate limiting, concurrency, retries, quota accounting, and cache refreshes in the backend import module.
- Apply tag confirmation, rejection, and removal rules transactionally and make them safe under concurrent voting.
- Store threshold values in configuration instead of embedding them in business logic.
- Use migrations for every database schema change.
- Keep secrets out of the repository and provide them through environment variables.
- Prefer PostgreSQL search and aggregation before adding specialized infrastructure.
- Keep the first implementation understandable and avoid abstractions without a current use case.

## Documentation rules

- Spanish documentation belongs in `documents-sp/`.
- English documentation belongs in `documents-en/`.
- Maintain equivalent Spanish and English documents when architecture or product behavior changes materially.
- Spanish file names use Spanish terms; English file names use English terms.
- The current architecture documents are `documents-sp/arquitectura.md` and `documents-en/architecture.md`.
- The game-import exploration documents are `documents-sp/importacion-de-juegos.md` and `documents-en/game-import.md`; keep them equivalent when providers, import flows, or image policies change.
- The scaling and cache planning documents are `documents-sp/escalabilidad-y-cache.md` and `documents-en/scaling-and-cache.md`; keep them equivalent when service topology, capacity assumptions, cache policy, or scaling triggers change.
- The administration specifications are `documents-sp/administracion.md` and `documents-en/administration.md`; keep them equivalent when administrator scope, moderation, auditing, or access rules change.
- `README.md` is the product description and source for the intended user experience.
- Architecture documents are the source for technical decisions.
- `progress.md` is the source for the current implementation status, completed work, and remaining work.
- Update `progress.md` before reporting an implementation task complete. Record newly completed behavior, remove stale pending items, identify the next practical step, and include the verification performed.
- Every final response that reports completed project work must include a clickable link to `progress.md`.
- Keep `progress.md` factual: do not mark planned, mocked, disabled, or partially implemented behavior as complete.
- Update `AGENTS.md` when a lasting project rule or agreed stack decision changes.

## Implementation expectations

- Favor small, reviewable changes.
- Preserve existing user work and unrelated changes.
- Add or update tests for behavior changes.
- Pay particular attention to recommendation uniqueness, saved selection retrieval, anonymous identity lifecycle, abuse limits, share-card freshness, tag proposal uniqueness, threshold application, and concurrent updates.
- Validate all external input at the API boundary.
- Return consistent API errors and paginate growing collections.
- Document new endpoints in OpenAPI.
- Run the relevant formatting, analysis, tests, and builds before reporting a change complete.

## Pending decisions

Do not silently decide the following when the choice would constrain later work:

- Anti-bot challenge activation thresholds and the production edge rate-limit policy.
- Final share-card formats, image rights policy, and whether direct social integrations are needed.
- The game metadata provider or provider combination.
- Administrative authentication provider and whether the first release supports one or several administrative identities.
- Imported image storage, attribution, and removal policy.
- The object storage and deployment providers.
- Recommendation formulas beyond the agreed dashboard rankings.
- Treatment of regional or platform specific release dates.
- Treatment of editions, remakes, and remasters.

Record an agreed decision in both architecture documents and update this file when it becomes a durable rule.
