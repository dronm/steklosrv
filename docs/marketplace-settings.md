# Marketplace settings

Apply migration `000178_marketplace_settings` after migrations 176 and 177,
then deploy the updated backend and frontend.

| Field | Form label | Type | Seeded values |
| --- | --- | --- | --- |
| `title_max_length` | Заголовок | Nullable positive integer | `drom`: 180; `avito`: 90 |
| `supports_postpayment` | Постоплата | Boolean | `avito`: true |
| `supports_installments` | Рассрочка | Boolean | `site`: true |
| `supports_wholesale_discount` | Оптовая скидка | Boolean | `site`, `drom`: true |
| `supports_fitting` | Примерка | Boolean | `site`, `drom`, `avito`: true |
| `supports_return_guarantee` | Гарантия возврата | Boolean | `site`, `drom`, `avito`: true |
| `supports_packaging` | Упаковка | Boolean | `site`, `drom`, `avito`: true |
| `supports_gift` | Подарок | Boolean | `site`, `drom`, `avito`: true |
| `supports_delivery` | Доставка | Boolean | `site`: true |

All booleans are `NOT NULL DEFAULT false`. The title limit defaults to SQL NULL,
meaning no limit has been configured. Configured limits must be between 1 and
2147483647 characters. This change stores the configuration; it does not add
title truncation or change card generation behavior.

Seed values are applied once by the migration. Existing other marketplaces and
new rows receive the database defaults. Marketplace rows are not inserted by
this migration; the earlier catalogue migrations provide the known codes.

The existing routes handle the new fields:

- `POST /api/marketplaces`: accepts settings in the writable marketplace model.
- `PATCH /api/marketplaces/{code}`: updates supplied fields only. Explicit `false`
  disables a capability; `title_max_length: null` clears the title limit.
- `GET /api/marketplaces/{code}`: selects `public.marketplaces_detail`, including
  every setting and the profit rate reference.
- `GET /api/marketplaces`: retains `public.marketplaces_list`; none of the new
  settings are returned or shown in the collection.

The repeatable view definition lives in
`migrations/sql/marketplaces_detail.sql`. The migration includes the same SQL,
so it does not require a separate manual script run. Its rollback drops only
the new detail view and settings columns; the existing collection view and
profit rate reference remain intact. Deploy the prior application when rolling
the migration back.

The edit/create/copy form loads all settings and submits changes through the
existing marketplace API. Copy mode preserves the source settings; a new form
starts with an unset title limit and eight unchecked flags.
