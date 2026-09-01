BEGIN;

	-- Intentionally irreversible data synchronization.
	--
	-- Rows may have existed before this migration and the migration updates their
	-- names in place. Deleting the imported codes or restoring historical names on
	-- rollback could therefore destroy pre-existing catalogue data.

COMMIT;
