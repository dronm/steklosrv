begin;
alter table users alter column locale_id set default 'ru';
alter table users alter column pwd set not null;
commit;
