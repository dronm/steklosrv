begin;
 alter table product_parsers alter column schedule drop not null;
 alter table product_parsers alter column active drop default;
commit;

