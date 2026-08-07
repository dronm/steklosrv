begin;

alter table product_parser_stats alter column parser_id set not null;
alter table product_parser_stats alter column started_at set default now();
alter table product_parser_stats alter column started_at set not null;
alter table product_parser_stats alter column new_items set default 0;
alter table product_parser_stats alter column new_items set default 0;
alter table product_parser_stats alter column updated_items set default 0;
alter table product_parser_stats alter column downloaded_picts set default 0;

commit;
