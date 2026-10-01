BEGIN;

-- Intentionally retain catalogue data on rollback. Source combinations can already
-- exist before this seed, and newly inserted entries can later receive photos or
-- manual edits. A seed rollback must not delete those business records.
-- Reapplying the up migration is safe: existing combinations are left unchanged.

COMMIT;
