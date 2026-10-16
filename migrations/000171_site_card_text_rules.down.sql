BEGIN;

-- This data-only seed intentionally retains editable configuration on rollback.
-- Rows may predate migration 171 or have subsequent user edits; snapshots may be
-- referenced by marketplace drafts. Deleting by code cannot distinguish them.
-- To disable site generation, deactivate its templates or the site marketplace
-- through the existing catalogue GUI. Re-applying 171 only inserts missing rows.
DO $$
BEGIN
	RAISE NOTICE 'Migration 171 rollback retains site card text configuration and revisions; disable templates explicitly if required.';
END;
$$;

COMMIT;
