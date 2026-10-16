# Saved site cards

Apply migrations through **174**, restart the backend and rebuild the admin
frontend. Migration 174 replaces card revision history with one stored payload
per card. Keep earlier migration files as part of the upgrade path. Existing
`siteCard.list`, `siteCard.detail` and `siteCard.save` permissions are unchanged.

The Photos site-card preview remains a live calculation. Saving freshly
generates every active variant in the selected group/glass-kind scope and saves
the whole scope atomically. Saving an unpublished card keeps it unpublished.
**Saving a published card replaces its public API content immediately**, keeping
its publication status and publication dates. Saving does not start a Nuxt build.

## One stored content payload

`site_cards.id` is permanent and `photo_variant_id` is unique. Repeated saves
update the same card. A composite foreign key verifies variant/group/glass kind.
The `content` JSON is the version-1 `SiteCardPreview` envelope with exactly one
card. `contract_version` means API schema version, not a card history number.
The row also stores `generated_at` and a SHA-256 `content_hash`.

The hash excludes only the envelope's volatile `generated_at`; photo generation
times remain part of the comparison. An unchanged save returns
`unchanged_count`, retaining the content, generation time and business dates.
A changed save replaces the payload. Previous card content is not retained.

Every card needs a generated title that produces a slug; missing titles reject
the whole save. Unpublished cards may contain review warnings and unfinished
optional sections. Updates to published cards must pass publication validation
before replacement. Failure rolls back the whole scope, preserving existing
content, image references and publication state.

## Permanent identity and URLs

On first save, the generated title is transliterated with
[`github.com/gosimple/slug` v1.15.0](https://github.com/gosimple/slug/tree/v1.15.0)
and its Russian setting. Slugs contain lowercase ASCII letters, numbers and
hyphens; the base is limited to 220 characters. Collisions append the permanent
card ID and, if necessary, a further numeric suffix. The database also enforces
uniqueness. Subsequent title, year, name, photo and text changes retain the ID
and slug. There is no slug-edit API.

Removed variants are unpublished and retain their ID, slug, sole content and
current image references. Restoring the same variant reuses its card but
requires explicit publication. `is_active` describes variant availability,
independently of `is_published`. Physical deletion of a referenced variant or
owning group remains restricted.

## Protected images

`site_card_assets` links every distinct emitted `media_asset_id` directly to the
card, recording stored path, preview path and checksum. This includes the direct
`site_header` bank image. Raw AGC images and unused templates are excluded.

Saving locks image rows in deterministic order and replaces content and image
references in one transaction. Media replacement/deletion takes conflicting
locks; conflicting source changes cause a retry. Foreign keys and media-service
checks protect images referenced by current content, including unpublished
cards. Replacement releases obsolete references. It does not blindly delete
files: Photos, the bank or other cards may still use them, and existing cleanup
checks apply.

## Authenticated API

All routes are under `/api` and use existing authentication.

| Method | Route | Permission | Result |
|---|---|---|---|
| GET | `/vehicle-groups/{vehicleGroupID}/site-cards?glass_kind=windshield` | `vehicleGroup.detail` | Live preview; no card-content writes |
| POST | `/vehicle-groups/{vehicleGroupID}/site-cards/save?glass_kind=windshield` | `siteCard.save` | Fresh generation and atomic scope save |
| GET | `/site-cards?vehicle_group_id=42&glass_kind=windshield&limit=50&offset=0` | `siteCard.list` | Saved metadata, including inactive variants |
| GET | `/site-cards/{id}` | `siteCard.detail` | Metadata and the sole content |
| GET | `/site-card-slugs/{slug}` | `siteCard.detail` | The same detail resolved by slug |

Save requires `glass_kind` and accepts no editable JSON; omit the body or send
`{}`. Supported kinds are `windshield`, `rear_glass`, `side_glass` and `other`.
Saved-list group/kind filters are optional. Pagination defaults to 50 rows,
maximum 100, with a nonnegative offset. Unknown/repeated query parameters are
rejected. Unknown cards return 404.

Save returns `cards`, `created_count`, `updated_count` and `unchanged_count`.
Lists return `rows` and `total`. Detail is `{card, content}`, where `content` is
the one-card preview envelope. Metadata includes identity, title, variant
availability, schema version, generation time, hash, creation/update dates,
publication state/dates and source-check state.

[site-card-storage.schema.json](site-card-storage.schema.json) defines these
responses. Its default validates detail; `$defs` provides `savedCard`, `list`
and `saveResult`. Content reuses
[site-card-contract.schema.json](site-card-contract.schema.json).
The former `/site-cards/{id}/revisions` and
`/site-cards/{id}/revisions/{revision}` routes are removed and return 404.

## Upgrade from revision storage

Migration 174 preserves IDs, slugs, publication state and publication dates.
Published cards retain their previously published payload, avoiding a silent
switch to a later saved draft. Unpublished cards retain their latest saved
payload. Image references are copied only for the retained payload. Other card
payloads/history-only references are discarded; obsolete card-history tables
and columns are removed. Source comparisons refresh for the new semantics.

`card_template_revisions` remains part of the separate text-generation engine.
The internal source-change counter invalidates comparison caches and does not
store card versions.

See [site-card-publication.md](site-card-publication.md) for publication, source
checks and public retrieval. Nuxt pages/build/deployment are separate steps.
