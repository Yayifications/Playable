# Scaling, caching, and capacity

Playable should grow from a small, measurable architecture. The first stage does not require Redis or a network of microservices: PostgreSQL holds metadata and computed results, while object storage and a CDN deliver images. External provider APIs participate only in import and synchronization jobs; a visit never depends on IGDB, RAWG, or another provider.

The quantities and sizes in this document are initial planning assumptions, not guaranteed capacity. They will be adjusted using real traffic, latency, storage, and cost metrics.

## Data flow

```text
IGDB or RAWG
     |
     v
Import worker ---> PostgreSQL (normalized metadata)
     |
     +-----------> object storage
                         |
                         v
                        CDN
                         |
User ---> web application ---> Playable API ---> PostgreSQL
```

The worker controls credentials, quotas, retries, deduplication, and updates. The public API reads local data. Images are rehosted and transformed only when provider terms and licenses permit it; otherwise, Playable keeps an authorized reference and a local fallback asset.

## Services required for the first version

| Service | Initial quantity | Responsibility |
| --- | ---: | --- |
| Next.js web application | 1 instance | Pages, navigation, and interactive UI |
| Go API | 1 instance | Catalog, recommendations, tags, search, and administration |
| Go worker | 1 small instance | Imports, synchronization, and image processing |
| PostgreSQL | 1 managed instance | Metadata, participation, jobs, and aggregate results |
| Object storage | 1 bucket | Authorized covers, screenshots, and share cards |
| CDN | 1 distribution | Delivery and caching of images and other public assets |
| Scheduler | 1 managed schedule | Start synchronization, maintenance, and retry jobs |

The worker can be the same Go binary as the API, run with a different command. The scheduler can be supplied by the deployment provider and does not need a dedicated machine. Local development only needs `web`, `api`, `worker`, and `postgres`; MinIO can emulate S3-compatible storage when useful.

## What counts as cache

- **Catalog metadata:** normalized PostgreSQL rows with provenance and update dates.
- **Read responses:** HTTP headers and CDN caching for public content that tolerates a short delay.
- **Images:** WebP or AVIF variants in object storage, delivered through a CDN with versioned URLs.
- **Rankings and verdicts:** aggregate results stored in PostgreSQL and recomputed on writes or by short jobs.
- **Provider snapshots:** relevant responses for auditing and reprocessing, only when provider terms allow retention.

Redis is not required initially. PostgreSQL can handle persisted jobs, locks that prevent duplicate imports, aggregates, initial search, and basic rate limiting. Redis will be evaluated only when multiple instances need distributed coordination, queues have high volume, or metrics show that a hot query cannot be served efficiently with PostgreSQL and the CDN.

## Initial storage estimate

As a conservative planning assumption per game:

| Content | Estimate per game |
| --- | ---: |
| Normalized metadata | 10 to 50 KB |
| Relevant provider snapshot | 20 to 100 KB |
| Optimized cover | 150 to 400 KB |
| Up to five optimized screenshots | 1 to 3 MB |
| Generated social cards | 200 to 600 KB |

The indicative total is **2 to 4 MB per game** when images are retained. Metadata is much smaller than screenshots and their transfer cost.

| Catalog | Images and cards | Metadata and snapshots |
| ---: | ---: | ---: |
| 10,000 games | 20 to 40 GB | Less than 2 GB |
| 50,000 games | 100 to 200 GB | 3 to 8 GB |
| 100,000 games | 200 to 400 GB | 6 to 15 GB |

These figures must be validated with a real sample before purchasing capacity. Usage can be reduced by limiting screenshots, producing derived sizes, deduplicating by hash, and generating social cards on demand. Originals should be removed only when doing so does not compromise required quality, auditability, or license conditions.

## Quantities by stage

### Development and validation

- One web, API, and worker instance.
- One PostgreSQL instance.
- One bucket and CDN distribution when image work begins.
- Daily backups once data is no longer disposable.
- No Redis, read replica, or external queue.

### Small launch

For hundreds or a few thousand daily users, the proposed starting point is:

- One or two web instances and one or two API instances.
- One small worker.
- Managed PostgreSQL with approximately 2 CPU, 4 GB of memory, and 50 to 100 GB of initial disk.
- Scalable object storage, CDN, automated backups, and monitoring.

The second instance provides availability. It will not be added before the provider, outage risk, or measurements justify it.

### Measured growth

As a reference for tens of thousands of daily users, not an advance commitment:

- Two to four horizontally scaled web and API instances.
- Two or three workers according to backlog and job duration.
- PostgreSQL with 4 to 8 CPU and 16 to 32 GB of memory.
- A read replica only when reads justify it.
- Managed Redis or an external queue only for a demonstrated distributed need.

Scaling decisions will be triggered by metrics: sustained CPU or memory usage, 95th percentile latency, PostgreSQL connections and slow queries, queue depth, errors, CDN hit rate, storage, and transfer.

## Initial freshness policy

| Content | Proposed initial policy |
| --- | --- |
| Public game responses | Cache for 5 to 15 minutes when they contain no private state |
| Unreleased games | Synchronize daily or every few days |
| Recent games | Synchronize every 7 to 14 days |
| Older games | Synchronize every 30 to 90 days |
| Versioned images | 30 days to 1 year |
| Playable or Unplayable vote | Write immediately to PostgreSQL |
| Community verdict | Update on voting or through a short aggregation job |

Image URLs should contain a version or hash, for example `/games/1942/cover-v3.webp`. This lets the CDN retain a copy for a long time without frequent invalidation. The policy will be adjusted for provider terms and observed change frequency.

## Work to finish before scaling

Additional infrastructure is not the next product objective. Before adding Redis, replicas, multiple workers, or advanced automation, the project should complete:

1. Select the identity model and minimum abuse protection.
2. Implement the shareable community verdict vertical.
3. Build search and filters with PostgreSQL and measure their queries.
4. Run an IGDB and RAWG technical spike and obtain written confirmation for metadata and image conditions.
5. Design the administrative import, preview, approval, and deduplication flow.
6. Select object storage and deployment only when there is an image flow to test.
7. Add metrics, logs, alerts, and backups before an open launch.
8. Run a simple load test with explicit targets before increasing capacity.

## Signals for adding infrastructure

| Possible change | Signal that justifies it |
| --- | --- |
| Second web or API instance | Required availability or sustained saturation |
| More workers | The queue grows faster than it is processed |
| Redis | Measured distributed coordination or hot-query need |
| Managed queue | Volume, retries, or isolation that PostgreSQL no longer handles comfortably |
| PostgreSQL replica | Reads remain a demonstrated bottleneck after index and query optimization |
| Separate search engine | PostgreSQL fails measured relevance or latency targets |

Each addition should record the observed problem, supporting metric, operating cost, and rollback path. Until then, the modular monolith, PostgreSQL, object storage, and CDN remain the preferred route.
