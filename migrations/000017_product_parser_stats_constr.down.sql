begin;

alter table product_parser_stats alter column parser_id drop not null;
alter table product_parser_stats alter column started_at drop default;
alter table product_parser_stats alter column started_at drop not null;
alter table product_parser_stats alter column new_items drop default;
alter table product_parser_stats alter column new_items drop default;
alter table product_parser_stats alter column updated_items drop default;
alter table product_parser_stats alter column downloaded_picts drop default;

commit;
