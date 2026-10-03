# Vehicle photo storage (migration 158)

Repeated Photo-tab blocks now represent the distinct expanded vehicles from the
Bodies tab's analogue list. A source body ID identifies each vehicle. A saved
slot is scoped to the group currently being edited as well as that body:
`(vehicle_group_id, vehicle_group_body_id, slot)`.

A body reached through several prefix/twin paths shares one block in that group.
The same analogue used by another group has independent saved photos. Changing
an analogue label does not change its body ID.

The test database is explicitly allowed to be reset. Applying migration 158
therefore drops `vehicle_group_subgroup_photos` and creates an empty
`vehicle_group_vehicle_photos` table. Old prefix photos are not copied to
vehicles: there is no reliable assignment when a prefix has several bodies.
The media bank, media assets, AGC carousel items, common Photo-tab slots,
packaging settings and other group-level photos are retained.

The down migration resets the new repeated slots and recreates the empty old
prefix table with its complete schema through migration 157. It does not restore
old saved prefix assignments. Historical migrations 151–157 remain unchanged.

The new table retains references to templates and source AGC items. Deleting an
AGC item clears `source_item_id`; deleting an owning group or source body removes
its saved vehicle slots. Referenced media assets are protected from deletion.

## API and identity

- `GET /api/vehicle-groups/{vehicleGroupID}/photos/vehicles` returns `{vehicle_group_id, article, brand, vehicles, photos}`. Vehicles come from the same recursive analogue query and expanded formatter as Bodies, including linked groups and transitive analogues. Headings contain exactly their expanded descriptions. Identical descriptions appear once, using the lowest source body ID as the deterministic representative.
- Vehicle fields are `{id, source_variant_id, source_vehicle_group_id, name, car_name, russian_name, year_from, year_to}`. `id` identifies the source body, not a prefix or array position. Main-photo defaults use that vehicle's brand/model, Russian names and body years.
- `POST /api/vehicle-groups/{vehicleGroupID}/photos/vehicles/{vehicleID}/{main|catalog|customer}/process` accepts the existing multipart source/text/logo fields. It requires the vehicle to be in the current expanded list before processing and again before publication. AGC sources always belong to the owner group, even when the car is an analogue from another group.
- `DELETE /api/vehicle-groups/{vehicleGroupID}/photos/vehicles/{vehicleID}/{main|catalog|customer}` removes only that owner's saved slot. A detached vehicle's saved slot can still be cleared by its ID. Read responses omit detached/inactive vehicles and their photos; unchanged body records regain their saved results if linked again.

Every vehicle block opens folded. The three common photo sections remain one group, now headed **ОБЩИЕ ФОТО ДЛЯ ВСЕХ АВТОМОБИЛЕЙ**. Predefined templates, logo flags, source previews, packaging, certificates and distinct AGC usage counting keep their existing behavior. The old `/photos/subgroups` endpoints are replaced by `/photos/vehicles`.
