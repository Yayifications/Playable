# Playable Architecture

Playable will be a simple web application whose primary interaction is recommending a video game through one of two choices: **Playable** or **Unplayable**. The architecture must keep that experience simple while supporting search, filters, community tag consensus, activity-based recommendations, and visual cards that share the community verdict.

The first version will be a modular monolith with a separate frontend and backend API. Microservices will not be introduced unless the size or operational needs of the product justify them.

## Primary stack

| Area | Technology |
| --- | --- |
| Frontend | Next.js with App Router and TypeScript |
| User interface | React and Tailwind CSS |
| Backend | Go with Gin |
| API contract | REST documented with OpenAPI |
| Database | PostgreSQL |
| Data access | pgx and sqlc |
| Migrations | Goose |
| Search | PostgreSQL Full Text Search and pg_trgm |
| Images | S3 compatible object storage |
| Local development | Docker Compose |
| Continuous integration | GitHub Actions |
| Testing | go test, Vitest, and Playwright |

Stable and compatible tool versions will be selected when implementation begins. Exact versions will be recorded in the project configuration files.

## System overview

```text
Browser
   │
   ▼
Next.js and TypeScript
   │ REST
   ▼
Go API with Gin
   ├── Identity and abuse prevention
   ├── Game catalog
   ├── Playable and Unplayable
   ├── Tags and proposals
   ├── Search and filters
   ├── Rankings and recommendations
   └── Shareable visual cards
          │
          ▼
      PostgreSQL

Covers, screenshots, and persisted cards ──► S3 compatible object storage
```

Next.js will handle presentation, navigation, and interactive browser state. The Go API will contain the business rules and will be the only layer that writes directly to PostgreSQL. Object storage will hold image files, while PostgreSQL will store their metadata and locations.

## Repository organization

```text
playable/
├── apps/
│   ├── web/                 # Next.js and TypeScript
│   └── api/                 # Go and Gin
├── database/
│   ├── migrations/          # PostgreSQL migrations
│   └── queries/             # Queries processed by sqlc
├── infrastructure/
│   └── compose.yaml         # Local services
├── documents-sp/            # Spanish documentation
├── documents-en/            # English documentation
├── AGENTS.md
└── README.md
```

The structure will be created incrementally. Empty directories do not need to be added before code uses them.

## Backend modules

The API will be divided by product capability:

- **Identity:** persistent anonymous identity for recommendations and proposal support, without public accounts.
- **Abuse prevention:** limits by identity, network address, and endpoint, automation signals, and selective challenges.
- **Games:** details, developers, publishers, release dates, platforms, and images.
- **Import:** provider adapters, previews, deduplication, batches, administrative approval, and auditing.
- **Recommendations:** the saved Playable or Unplayable selection for each participation identity and game.
- **Tags:** the catalog of confirmed mechanics and characteristics.
- **Tag proposals:** suggestions to add tags with continuous voting before and after confirmation.
- **Search:** text search, combined filters, and sorting.
- **Discovery:** trends, recent activity, top lists, and recommendations.
- **Shareable content:** community verdicts, social metadata, and visual card generation.

The modules will live in a single Go application, but their rules, services, and queries must remain separated.

## Initial domain model

The main entities will be:

- **ParticipationIdentity:** an anonymous identity that may submit a recommendation and support tag proposals from one browser.
- **Game:** name, description, release date, developer, and publisher.
- **GameImage:** cover or gallery image associated with a game.
- **Platform:** console, system, or device on which a game is available.
- **GamePlatform:** relationship between a game and a platform.
- **Tag:** a reusable genre, mechanic, or characteristic.
- **GameTag:** a confirmed tag for a game.
- **GameTagVote:** an identity's feedback that a confirmed tag fits (`+1`) or does not fit (`-1`); absence of a vote is neutral.
- **GameRecommendation:** a participation identity's Playable or Unplayable selection for a game.
- **ExternalGameSource:** a game's provider identifier, provenance, and attribution link.
- **ImportJob:** a single or batch run with status, errors, and responsible administrator.
- **ImportItem:** a normalized candidate awaiting review, approval, or rejection.
- **TagProposal:** a proposal to add a tag.
- **TagProposalVote:** a participation identity's support (`+1`) or opposition (`-1`) to a proposal; absence of a vote is neutral.
- **TagProposalReport:** one spoiler or inappropriate-content report per identity and proposal.

PostgreSQL must enforce the rules that protect data consistency. These include:

- Only one active recommendation exists per participation identity and game.
- A game cannot contain the same platform twice.
- A game cannot contain the same confirmed tag twice.
- A participation identity can store only one vote per proposal and one vote per confirmed game tag.
- A proposal cannot be applied twice.

## Playable and Unplayable flow

1. A user opens a game page.
2. The API returns the game and the user's saved selection when one exists.
3. The user selects Playable or Unplayable.
4. The API creates or updates the recommendation in an atomic operation.
5. The interface marks the active choice.
6. The interaction becomes available to rankings and recommendations.

The choice will always be presented as Playable or Unplayable. The application will not display stars, scores, or numeric ratings.

## Anonymous identity and abuse prevention

Public participation exclusively uses an anonymous identity. Public accounts, registration, sign-in, aliases, avatars, and profiles are not implemented. The API creates a random identifier on the first write and returns it in a signed, `HttpOnly`, `SameSite=Lax` cookie with a one-year lifetime, renewed on participation. Production cookies use `Secure`; local HTTP development omits it. PostgreSQL enforces one recommendation per identity and game and one tag vote per identity and proposal.

Every real recommendation, proposal-vote, or confirmed-tag-vote change also stores the connection's approximate country code at that moment when the deployment can obtain it from a trusted edge or CDN. This is observed location, not nationality or residence: a VPN or proxy produces its exit country. The source IP is never persisted. Historical interactions and interactions without a valid signal remain unknown; repeating an unchanged selection neither rewrites its attribution nor creates another event. Tag-vote changes back to neutral are retained in vote history.

Next.js reads only the header configured by `EDGE_COUNTRY_HEADER`, normalizes a two-letter code, and signs it with `INTERNAL_PROXY_SECRET` before forwarding it to the API. The signature includes a timestamp and expires after five minutes. Public infrastructure must overwrite or strip client-supplied values for that header and prevent direct access to the API; an invalid signature never blocks participation and only discards the country.

Geographic analysis is deliberately kept in the backlog while data accumulates. Country endpoints, filters, rankings, exclusions, cohorts, and administrative geographic reports must not be created until a new explicit decision determines that the sample is sufficient and minimum privacy and quality thresholds have been agreed. Capturing the data now does not make it public.

The identity belongs to the browser and may be lost when data is cleared or the person changes devices. It is not intended to prove one unique person. An IP address will not be treated as the primary identity, and fingerprinting must not be treated as proof of a unique person.

Automation protection will remain independent from the account model and combine:

- Rate limits by identity, IP, network range, and endpoint.
- Stricter limits for recommending and supporting proposals than for reading the catalog.
- Request size limits, timeouts, and concurrency limits.
- CDN, WAF, and edge DDoS mitigation for volumetric attacks.
- Anti-bot challenges only when suspicious signals appear, with server-side token validation.
- Event logging, metrics, and alerts for spikes and coordinated patterns.
- Temporary restrictions or lower internal influence for new identities when manipulation is detected.

The application layer now limits write request bodies to 64 KiB, applies read, write, and idle timeouts, restricts CORS to the configured web origin, and logs rejected origins and rate-limit events without including the identity or IP in the event. The web application and API send CSP, frame protection, `nosniff`, referrer, and permissions policies; production responses also send HSTS. Outside development, the API refuses to start when the identity secret is shorter than 32 characters or the web origin is not a pathless HTTPS origin. These controls do not replace concurrency limits, trusted proxy configuration, distributed rate limiting, a WAF, or DDoS mitigation that the deployment environment must provide or configure.

None of these signals can prove that an interaction belongs to one unique person. The goal is to raise the cost of abuse without harming the one-click flow.

Implementation will follow the [OWASP bot management and anti-automation guidance](https://cheatsheetseries.owasp.org/cheatsheets/Bot_Management_and_Anti-Automation_Cheat_Sheet.html), the [OWASP denial-of-service guidance](https://cheatsheetseries.owasp.org/cheatsheets/Denial_of_Service_Cheat_Sheet.html), and [Cloudflare Turnstile token-validation guidance](https://developers.cloudflare.com/turnstile/turnstile-analytics/challenge-outcomes/).

## Tag consensus flow

Confirmed tags describe the mechanics and characteristics the community recognizes in a game. No user can add or remove them directly.

1. A user proposes a short mechanic name; the proposer starts with support.
2. The API normalizes equivalent names and accepts only 2–40 characters, at most five words, Unicode letters or numbers, spaces, and hyphens. URLs, emoji, and blocked inappropriate terms are rejected.
3. Each identity may approve, oppose, or return to neutral. Both sides use separate positive counts; changing the selection replaces the previous vote.
4. When approvals minus oppositions is greater than `5`, a transaction attaches the tag and marks the proposal applied.
5. Previous votes transfer to the confirmed tag and continue counting with later votes. If oppositions become greater than approvals, the same transactional rule removes the tag from the game.
6. While still pending, the proposal is deleted immediately if oppositions become greater than approvals. It is also deleted after 14 days without reaching confirmation.
7. Each identity may report a pending proposal once as a spoiler or inappropriate. Three unique reports hide it for review.

The confirmation margin is configured with an initial value of `5`; the comparison is strictly greater. PostgreSQL locks the proposal or game-tag relationship while changing a vote, calculating both counts, confirming or removing the tag, and preserving one selection per identity. This prevents inconsistent outcomes under simultaneous updates. Fourteen-day cleanup runs when mechanics are read or proposed; a periodic job may later guarantee cleanup even when a game receives no visits.

The interface normally shows only confirmed tags and a gear control. That control opens a compact panel for proposing mechanics and choosing `fits`, `does not fit`, or neutral on both proposals and confirmed tags. If a vote creates an opposition majority on a confirmed tag, it disappears from the list immediately.

## Search and filters

PostgreSQL provides public search without calling IGDB. Autocomplete searches names and aliases with partial matching and `pg_trgm` similarity. Advanced search also queries descriptions, developers, and publishers, and combines release-date range, platforms, verdict, and confirmed tags.

Implemented structured filters include:

- Playable or Unplayable.
- Tags and mechanics.
- Developer.
- Publisher.
- Release date.
- Platforms, consoles, and devices.

Filters can be combined. Platforms match any selected value; every included tag must be present, while any excluded tag removes the game from the result. Results are paginated. Elasticsearch will not be introduced while PostgreSQL satisfies the product's volume and search requirements.

## Rankings and recommendations

The first version uses PostgreSQL queries and aggregations to show:

- Games with the most recent interaction.
- Top 10 Playable games.
- Top 10 Unplayable games.
- The ten games with the most interactions in the current UTC calendar month.
- Related games based on tags.
- Recommendations based on shared user patterns.

A ranking interaction is a new binary recommendation or an actual change between Playable and Unplayable. Repeating the same selection does not create an event. `game_recommendation_events` preserves this history; when introduced, each existing recommendation contributed only its last known activity because earlier changes cannot be reconstructed. Counts are used internally for ordering, while public tables show the cover, name, and current binary verdict, never a numeric rating.

Machine learning is not required for the first version. Rules should remain understandable, testable, and easy to adjust as real usage data becomes available.

## Visual cards and social distribution

Each game page may generate a visual card containing its cover or a selected image, the game name, and the community verdict **Playable** or **Unplayable**. Stars, scores, and percentages will not replace the binary verdict.

The first version will use square and vertical templates reusable on Instagram, TikTok, and other social platforms. The application will offer:

- Downloading the card as an image.
- Copying the canonical game link.
- Web Share API support to open the native share menu when compatible.
- Open Graph metadata with a generated social image for link previews.
- Download and copy fallbacks when the browser cannot share files directly.

Next.js currently renders 1080 × 1080 square PNGs, 1080 × 1920 vertical PNGs, and 1200 × 630 Open Graph images from API data. The generation route includes the Playable logo, the game image and name, and the aggregate verdict calculated by the backend. The preview refreshes when the verdict changes during the session.

Responses temporarily use `Cache-Control: no-store` so an old result is not retained. Expiration or verdict-change invalidation must be defined before caching is enabled. A downloaded image represents the verdict at the time it was generated.

Direct publishing through platform-specific social APIs is outside the first version. It may be evaluated after their requirements, permissions, and restrictions are understood. A policy for using game covers and screenshots must also be selected before generating public content at scale.

## API and validation

The frontend and backend will communicate through JSON over HTTP. Endpoints will be documented with OpenAPI.

The API must:

- Validate input at system boundaries.
- Return consistent errors.
- Paginate collections that can grow large.
- Protect write operations according to identity and risk level.
- Prevent the frontend from depending on PostgreSQL implementation details.
- Keep safely repeatable operations idempotent where appropriate.

## Administrative access

Public participants will not authenticate. Authorization for the administrative panel will remain separate from anonymous participation and must protect manual creation, import, review, publication, moderation, and operational supervision. The first version will be a small private panel with a draft queue, game review, and import/worker status; it will not be a public account system or general CMS. Every sensitive action will be authorized in the API and retain an audit trail. The concrete authentication mechanism remains a pending decision. The complete scope is in [Playable administration](administration.md).

## Images

Covers, galleries, and shareable cards that need persistence will be stored outside PostgreSQL in an S3 compatible service. PostgreSQL will hold the reference, image type, and metadata.

Uploads must validate format and size. Images should be served at appropriate dimensions to avoid transferring original files unnecessarily.

## Catalog import

Games may be created manually or imported from external providers only through an administrative workflow and a backend module that remains independent from each provider. Participants cannot create, suggest, or import games. The public browser will not call these APIs directly or receive their credentials. Public pages will read only the normalized PostgreSQL copy; a visit will never wait for IGDB, RAWG, or another source.

Single and batch imports will follow search, normalization, duplicate detection, preview, administrative approval, and transactional publication. Batch jobs will be persisted in PostgreSQL and must be idempotent, retryable, and auditable. No external result will be published automatically in the initial catalog.

The IGDB adapter obtains and renews OAuth tokens only in the backend and limits requests to three per second. The bootstrap command completes a total target through recent, classic, and popular game segments; it is resumable and idempotent, preserves the JSON snapshot and `IGDB + ID` provenance, and records response bytes, inserted or updated rows, and observed PostgreSQL growth per request. The approved local load contains 5,000 real games; user visits read only PostgreSQL.

An incremental IGDB worker checks a configurable recent-release window every day, defaulting to 30 days, 1,000 candidates, and 04:00 UTC. It runs at startup and then at the configured hour, while PostgreSQL prevents more than one completed execution per UTC day and more than one concurrent job. Jobs abandoned for over 30 minutes are marked failed, and errors retry after one hour. New games are stored as `draft`; existing drafts may be refreshed, but this worker never changes or demotes a `published` game. Publication still requires administrative review and approval.

Production will be initialized from a reviewed, versioned JSON export containing only published games with provenance, their aliases, images, platforms, relations, and provider snapshots. The exporter reads the six allowed tables from an ordered, repeatable snapshot. It excludes users, identities, recommendations, community tags, proposals, votes, reports, and operational import-job audit data.

The importer fully validates the format, version, size, UUIDs, dates, unique keys, and references before writing. Loading runs under a lock and one transaction; importing the same artifact again is idempotent, while any divergent destination metadata aborts without overwriting or deleting data. Deployments will apply migrations but will not redownload or rebuild the full catalog; after bootstrap, additions and updates will be incremental.

Every imported game and image will retain its source, external identifier, retrieval date, attribution, and known usage conditions. Covers and screenshots will only be downloaded or referenced when provider terms permit it.

IGDB and RAWG are candidates for a technical spike; Wikidata and Wikimedia Commons may supplement metadata and properly licensed images. Giant Bomb is not a current candidate because its game API is unavailable. The detailed comparison and design are in [game import and external sources](game-import.md).

## Testing

Tests will focus on the rules that affect community trust:

- Create and change a recommendation without duplicating it.
- Retrieve a participation identity's saved selection.
- Prevent duplicate support for tag proposals.
- Apply a proposal exactly once when it reaches the threshold.
- Preserve consistency when multiple users provide support concurrently.
- Combine search and filters correctly.
- Protect administrative routes.
- Preserve one recommendation per anonymous identity.
- Apply rate limits and anti-bot challenges correctly.
- Generate shareable cards with the current game and verdict.
- Provide download or copy fallbacks when file sharing is unsupported.

Go will use unit and integration tests. The frontend will have component tests, and Playwright will cover the primary end-to-end flows.

## Development and delivery

Docker Compose will start the services required for local development. GitHub Actions will verify formatting, static analysis, tests, and builds before changes are integrated.

Every database change must use a versioned migration. Sensitive values will be supplied through environment variables and must never be committed to the repository.

## Pending decisions

- Anti-bot challenge activation thresholds and production edge rate-limit policy.
- Final share-card formats and the game-image usage policy.
- Future need for direct social-platform integrations.
- Provider or provider combination for game imports.
- Administrator authorization and batch-approval rules.
- Provenance, attribution, storage, and removal policy for imported images.
- S3 compatible storage provider.
- Deployment provider.
- Exact formulas for trends and recommendations.
- Rules for games with multiple release dates by platform or region.
- Policy for editions, remakes, and remasters.

These decisions should be documented before their implementation makes them difficult to change.
