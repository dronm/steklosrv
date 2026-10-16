# Site card publication and public retrieval

Apply migrations through **174**, restart the backend and rebuild the admin
frontend. Existing `siteCard.publish`, `siteCard.unpublish` and `siteCard.check`
permissions remain unchanged. They are granted to `admin`; assign other roles as
needed and sign in again if permissions are cached in the session.

## Saving and publication

Each Photos variant has one permanent card with one stored content payload.
There is no separately saved draft or card history. The Photos panel provides
save/update, check, publish and unpublish actions.

Publishing exposes the sole saved content. It must match current sources and
have an active variant/group, active `site` marketplace, at least one eligible
active distributed product, a valid generated title and an up-to-date processed
main photo. Used photos requiring review and text-rendering errors must be
resolved. Missing optional sections do not block publication.

**Saving a changed published card replaces its live API content immediately.**
The update must pass publication validation before commit. Failure rolls back
the whole save scope, preserving existing content and image references. Saving
an unpublished card keeps it unpublished. Source edits alone do not replace
stored content; the administrator explicitly saves the generated changes. To
prepare incomplete content, unpublish the card before saving it.

`created_at` is permanent. `updated_at` records content or publication changes;
source checks alone do not change it. Content updates retain publication state
and dates. `published_at` records the last actual publish transition and
`unpublished_at` the last actual withdrawal. Repeated eligible publish/unpublish
actions and unchanged saves retain meaningful dates.

Unpublishing hides the card immediately, retaining its content and image
references. It does not depend on successful source generation, so broken source
data does not block withdrawal. Publishing again is explicit.

## Source changes and removed variants

Edits to generation sources increment a transactional source counter. Sources
include vehicle names/years/applicability, distributed products and features,
text templates, contacts, processed photos and the header bank entry. Derived
Photos caches, saved cards and comparison metadata do not invalidate themselves.
The counter is an internal invalidation token, not card history.

An exact comparison runs when a saved-card list/detail or public request finds
a dirty scope, or when **Проверить изменения** is pressed. Fresh generation is
compared with the sole stored content hash without replacing content. Unrelated
catalogue edits can invalidate the cache while leaving a card current.

Results are cached per group/glass kind, source counter, UTC year and rendering
context. The year/context account for open-ended title years and image URL
prefix. Clean reads reuse comparisons. No background worker is required:
changes are observed on the next relevant request. Direct SQL edits to watched
tables also invalidate checks.

| Metadata | Meaning |
|---|---|
| `source_status: unknown` | No exact comparison recorded yet |
| `source_status: current` | Stored content matches generated content |
| `source_status: outdated` | Generated content differs from stored content |
| `source_status: removed` | Variant unavailable or owning group disabled |
| `source_checked_at` | Comparison time; unchanged checks may retain it |

An outdated active publication remains visible until a successful save replaces
it. Partial source edits do not silently rewrite its products/applicability.
This is an editorial card feed, not a live stock or checkout feed.

A disappeared variant is automatically withdrawn before public selection,
counts and pagination. A card also cannot remain public with no eligible active
products or a disabled site. ID, slug, content and current image references
survive. Restoring eligibility requires explicit publication. Retrieval does not
depend on someone first opening Photos.

## Administration API

All routes below are authenticated and under `/api`. Saving/detail contracts are
in [site-card-storage.md](site-card-storage.md).

| Method | Route | Permission | Result |
|---|---|---|---|
| POST | `/site-cards/{id}/publish` | `siteCard.publish` | Updated card metadata; omitted body or `{}` |
| POST | `/site-cards/{id}/unpublish` | `siteCard.unpublish` | Updated metadata; omitted body or `{}` |
| POST | `/vehicle-groups/{vehicleGroupID}/site-cards/check?glass_kind=windshield` | `siteCard.check` | Exact check and saved scope metadata; omitted body or `{}` |

Publish no longer accepts a revision number. Unknown/editable fields are
rejected. Metadata includes `is_published`, `published_at`, `unpublished_at`,
`source_status` and `source_checked_at`. Variant `is_active` is reconciled before
current metadata reads. Publication permissions remain separate from saving.

## Public API for Nuxt

```http
GET /api/site/cards?glass_kind=windshield&limit=50&offset=0
GET /api/site/cards/{slug}
```

These routes require no session/permission and create no session cookie. GET
and HEAD bypass the admin session resolver. `Cache-Control: no-store` prevents
server-directed public caching from hiding updates or withdrawals. Admin routes
retain authentication and permission checks.

List filters include optional `glass_kind`, limit (default 50, maximum 100) and
nonnegative offset. It returns `contract_version: 1`, `rows`, `total`, `limit`
and `offset`, ordered by permanent card ID. Counts follow availability checks.
Detail returns 404 for unknown, unpublished or withdrawn slugs.

Summaries contain permanent `id`/`slug`, stored title, glass kind/caption,
`updated_at`, `published_at`, vehicle fields and `main_image_url`. Detail adds
populated sections and offers. There is no card revision field;
`contract_version` remains the API schema version.

Sections retain code, label, type, ordering and page/row/column layout. Common
text uses `text`. Images expose `image_url`; product-specific images/text use a
content-local `offer_key`. Each offer supplies its matching key, article, brand,
coverage status and exact applicability. The key is not a database ID. Render
product-specific copy with its associated offer.

The public projection omits internal product/binding/template/body/subgroup and
media asset IDs, diagnostics, review reasons, raw photos, workbook cells and
unused blocks. Inactive stored offers and dependent text/images are omitted,
as are empty unfinished sections. Render plain text escaped, preserving line
breaks where needed.

[site-card-public.schema.json](site-card-public.schema.json) defines list/detail.
Static Nuxt output still needs regeneration after content/publication changes;
these backend actions do not trigger a build or deployment.
