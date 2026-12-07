# Playable administration

This document defines the agreed scope of Playable's private administrator. It is a product and security specification; the panel is not implemented yet.

## Purpose

Playable will not have accounts, profiles, or authentication for public participants. Administration exists exclusively for quality control and operations: reviewing external data, publishing a trustworthy catalog, resolving ambiguous cases, moderating hidden content, and supervising automated processes.

The administrator does not turn Playable into a general-purpose CMS or replace community consensus for mechanics. Its initial scope should remain small, private, and auditable.

## Principles

- Administrative access will be independent from the anonymous participation cookie.
- There will be no public registration or way to turn an anonymous identity into an administrator.
- No provider or worker result will be published automatically.
- Sensitive actions will run in the Go API and use transactions when they affect multiple tables.
- Every important administrative change will retain the actor, date, reason, and previous and new values.
- The panel will not display or attempt to identify the people behind cookies, IP addresses, or public votes.
- The first version will favor one well-protected administrative function over a complex role system.

## Initial screens

### 1. Pending drafts

A queue will show games created manually or discovered by imports and the daily worker. It will support filtering by provider, date, import job, and status, and highlight missing data, external-identifier matches, and possible duplicates by name, date, platform, or edition.

The queue will not appear in the public application, and `draft` records will not participate in search, rankings, or recommendations.

### 2. Game review

The detail view will present:

- Normalized metadata: name, description, date, developer, publisher, and platforms.
- Cover, screenshots, source, attribution, and known usage conditions.
- Original provider snapshot and retrieval time.
- Missing or invalid field warnings.
- Possible duplicates, editions, remakes, remasters, expansions, or DLC.
- Differences from a local record when applicable.

The administrator may:

- Correct a draft without publishing it.
- Approve and publish it through a transactional operation.
- Reject it with a reason.
- Keep it pending.
- Link it as a duplicate of another game without automatically merging ambiguous data.
- Classify it as an edition, remake, remaster, expansion, or DLC when an agreed policy exists for those cases.

### 3. Imports and worker

An operational view will show:

- Last run, next run, and worker status.
- Candidates received, inserted, updated, or skipped.
- Requests, bytes, errors, retries, and available quota consumption.
- Running, completed, failed, or abandoned jobs.
- An explicit action to retry a failed job without allowing concurrent executions.

## Catalog management

The administrator may create a game manually and correct metadata, platforms, cover, and gallery. They may also remove a game from public view without immediately deleting its recommendations, votes, provenance, or history. Permanent deletion will be exceptional, require additional confirmation, and remain outside the normal initial workflow.

Updating a published game from a provider will require a visible diff and approval. The daily worker may refresh drafts but will never automatically overwrite or demote a published game.

Administration will not silently add or remove confirmed mechanics to bypass consensus rules. Tag intervention will be limited to moderation, restoration, rejection, and blocking of problematic content, with an audit trail.

## Moderation

The panel will include a queue for mechanic proposals hidden by reports. The administrator may:

- Restore a valid proposal.
- Reject it while retaining the reason.
- Block a term when it is a spoiler, inappropriate, or a repeated source of abuse.
- Inspect aggregated report reasons and counts without creating participant profiles.

The blocked-term list will become a manageable and auditable policy. Administrative decisions will not silently erase their history.

## Audit trail

Administrative actions will retain at least:

- Authenticated administrative identity.
- Action type and affected resource.
- Date and time.
- Reason when rejecting, removing, blocking, or forcing an operation.
- Previous and new values for metadata or status changes.
- Related provider, external identifier, and import job.

The history will be append-only from the normal application. Public responses will never expose internal audit data.

## Authentication and security

The concrete authentication mechanism remains pending. The preferred option is a trusted external provider for one or a few administrative identities, with MFA, no open registration, and no custom password-recovery implementation.

Regardless of provider, the panel must use:

- A secure, `HttpOnly`, `Secure`, and time-limited session.
- CSRF protection and strict origin validation.
- Authorization on every administrative endpoint, not merely a hidden interface.
- Rate limits, security-event logs, and session revocation.
- MFA and secrets kept outside the repository.
- Additional edge protection when supported by the deployment provider.

A secret URL, shared header, or anonymous cookie will not be acceptable administrative mechanisms.

## Outside the initial scope

- Public accounts or profiles.
- A general configurable role and permission system.
- Automatic publication from IGDB or another provider.
- Full business analytics or direct browser access to PostgreSQL.
- Arbitrary editing of participant recommendations or votes.
- Provider credentials exposed to the frontend.

## Recommended implementation order

1. Select the administrative authentication mechanism and record the decision in architecture.
2. Add any required administrative identity, audit, review, and rejection tables.
3. Protect a private administrative area and its endpoints.
4. Implement the draft queue and detail view for correction, approval, rejection, and duplicate marking.
5. Implement the worker jobs, errors, and retries view.
6. Implement the hidden-proposal and blocked-term moderation queue.
7. Add authorization, concurrency, audit, and state-transition tests before enabling the panel in production.

## Pending decisions

- Exact administrative authentication provider and mechanism.
- Whether the first version supports one or several administrative identities.
- Final image, attribution, and removal policy.
- Final treatment of editions, remakes, remasters, expansions, and DLC.
- Rules for removing and republishing games with existing participation.
- Audit-history retention and access.
