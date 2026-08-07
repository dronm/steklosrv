DROP TRIGGER IF EXISTS deploy_updates_notify_insert_trigger
	ON public.deploy_updates;

CREATE TRIGGER deploy_updates_notify_insert_trigger
AFTER INSERT ON public.deploy_updates
FOR EACH ROW
EXECUTE FUNCTION public.deploy_updates_notify_insert();

