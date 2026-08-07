BEGIN;

DROP TRIGGER IF EXISTS deploy_updates_notify_insert_trigger
	ON public.deploy_updates;

DROP FUNCTION IF EXISTS public.deploy_updates_notify_insert();

COMMIT;
