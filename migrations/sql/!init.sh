# 1. Dump from source (as your_user)
#pg_dump -h source_host -U your_user -d database_name -Fc > database_dump.backup
#use this:
pg_dump -U steklo -d steklo > steklo.sql


# 2. On target: Terminate connections and recreate database
psql -U postgres -d postgres << EOF
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE datname = 'steklo' AND pid <> pg_backend_pid();

DROP DATABASE IF EXISTS steklo;
CREATE DATABASE steklo OWNER steklo;
GRANT ALL PRIVILEGES ON DATABASE steklo TO steklo;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO steklo;
EOF

# Remove \restrict and \unrestrict lines and the blank line that follows
sed -i '/^\\restrict /d' steklo.sql
sed -i '/^\\unrestrict /d' steklo.sql

# 3. Restore (as your_user) - no special options needed!
psql -U steklo -d steklo -f steklo.sql
