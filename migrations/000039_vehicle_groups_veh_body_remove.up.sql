begin;
alter table vehicle_groups drop column if exists vehicles;
alter table vehicle_groups drop column if exists body;
commit;

