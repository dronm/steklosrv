# Upgrade to one saved content document per site card

Overlay the updated backend and frontend archives, apply migration
`000174_site_card_single_content.up.sql` after migration 173, rebuild the
frontend and restart the backend. Deploy both applications together because
the administrative API response shapes have changed.

## Files to delete when overlaying the archives

| Project | Files to delete |
| --- | --- |
| Frontend | None. Existing source files are updated in place. |
| Backend | None. Existing source files are updated in place. |

Keep migrations 172 and 173, including their down files. Fresh installations
still apply them before migration 174. Migration 174 removes the old card
revision tables from the database; deleting migration files is unnecessary.
The unrelated text-template revision system remains in use.

## Content and publication

Each Photos variant retains its permanent card ID and slug. The card stores
one generated content document, and its images are protected by
`site_card_assets`. Saving replaces the content and image references in one
transaction. Unchanged saves retain their generation and update timestamps.

Saving a published card changes the content served by the public API without
changing its publication status or publication date. Publication validation
runs before that replacement; a failed save leaves the previous content and
image references intact. Unpublishing retains the current saved content.
Publication dates change only on actual publication state transitions.

Source edits mark stored content as outdated until it is generated and saved
again. Removed or ineligible variants are automatically unpublished when
checked. Their IDs, slugs and sole saved content survive; restoring eligibility
requires explicit publication again.

## Existing data

Published cards retain the document currently visible to visitors. Unpublished
cards retain their latest saved document. Other saved documents and their
card-specific image references are discarded. The migration does not delete
image files. IDs, slugs, creation/update dates and publication dates are kept.

Migration rollback recreates the previous table structure with one reconstructed
revision per card. It cannot recover the discarded history.

## API changes

- Administrative detail now returns `{ "card": ..., "content": ... }`.
- Save results use `updated_count` in place of `revised_count`.
- Publish accepts an omitted body or `{}`.
- Card metadata has `contract_version`, `generated_at` and `content_hash`;
	`current_revision`, `published_revision` and `published_is_outdated` are removed.
- Revision history routes are removed.
- Public list/detail routes are unchanged. Their responses expose `updated_at`
	in place of a card revision number.

An API contract version or a source-change cache counter does not represent
stored card history. Static site regeneration remains a separate deployment
concern.
