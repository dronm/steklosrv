# Main menus

## Resolution

`GET /api/main-menus/for-user` resolves one complete menu scope:

1. An active user-specific menu, when the user has at least one active root item.
2. Otherwise, the menu assigned to the user's role.

User and role menus are replacements, not merged trees. Every menu item must belong to exactly one user or one role.

## Management API

- `POST /api/main-menus`
- `GET /api/main-menus`
- `GET /api/main-menus/{id}`
- `PATCH /api/main-menus/{id}`
- `DELETE /api/main-menus/{id}`
- `GET /api/main-menus/routes/autocomplete?q=vehicle&limit=20`

Writable fields:

- `role_id` or `user_id`, exactly one
- `parent_id`
- `caption`
- `route`
- `icon`
- `sort_order`
- `is_active`

The database rejects parents from a different role/user scope and rejects cyclic hierarchies.

## Route autocomplete

Routes are stored directly on menu items. A separate route table is unnecessary while routes have no additional metadata. The autocomplete endpoint returns distinct existing values and uses a partial prefix index on `lower(route)`.

## Cache

Resolved menus are cached in Redis per user and role. API create, update, and delete operations invalidate all resolved menus by incrementing a shared cache version. Database reads remain the fallback when Redis is unavailable.
