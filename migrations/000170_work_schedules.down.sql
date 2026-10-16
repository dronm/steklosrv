BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN ('workSchedule.create', 'workSchedule.list', 'workSchedule.detail', 'workSchedule.update', 'workSchedule.delete');
DELETE FROM public.permissions
WHERE code IN ('workSchedule.create', 'workSchedule.list', 'workSchedule.detail', 'workSchedule.update', 'workSchedule.delete');

-- Preserve any administrator-customized navigation and hide the retired route.
UPDATE public.application_routes SET is_active = false WHERE name = 'workSchedules';
DELETE FROM public.application_routes AS route
WHERE route.name = 'workSchedules'
	AND NOT EXISTS (SELECT 1 FROM public.main_menus AS menu WHERE menu.route_id = route.id);

DROP VIEW public.work_schedules_list;
DROP TABLE public.work_schedules;
DROP FUNCTION public.work_schedules_set_updated_at();

COMMIT;
