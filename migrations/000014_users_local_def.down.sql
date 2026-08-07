begin;
alter table users alter column locale_id drop default;
alter table users alter column pwd drop not null;
commit;

