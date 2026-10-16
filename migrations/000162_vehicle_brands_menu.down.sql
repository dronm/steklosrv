-- Menu links deliberately remain on rollback: vehicleBrands was registered
-- before this migration and remains a valid route. Removing links could delete
-- a user's subsequent menu customizations; this migration grants no permissions.
SELECT 1;
