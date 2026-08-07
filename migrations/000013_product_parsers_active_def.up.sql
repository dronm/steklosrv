begin;
alter table product_parsers alter column schedule set not null;
alter table product_parsers alter column active set default false;
commit;

