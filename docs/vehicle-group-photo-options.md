# Photo options from distributed products

Apply migration `000160_vehicle_group_photo_option_dependencies.up.sql`, deploy the backend, and rebuild the frontend. Migration 159 must already be applied. Existing image outputs, source previews, labels, and manufacturer selections remain available.

The common-photo GET response includes one `option_context`, calculated from current effective products with at least one subgroup or body distribution target in this group. Historical bindings without a live target do not contribute. Each product is counted once across its targets. Effective features, glass properties, color, and applicable feature-parameter values supply the list.

`first_product_id` identifies the first distributed product in ascending product
ID order, or is `null` when the group has no distributed products. The Photo-tab
summary shows a comma-separated list of options whose `product_ids` contain that
ID. A first product with no options produces an empty summary. Counts, option
scope, brand profiles, equipment labels, and processing signatures retain their
existing semantics; the summary has no count badges or color marking.

Each option provides its stable `code`, display `label`, supporting `product_ids`, `product_count`, and `all_products`. Supporting-product metadata remains available for processing and review. The equipment labels and allowed manufacturer profiles are projections of the same context. The legacy `equipment_labels` and `brand_defaults` response fields remain for compatibility; a manufacturer default is supplied only when there is exactly one real profile.

Manufacturer profiles preserve each actual product's full brand/color/acoustic/HUD/wire-heating combination. Processing accepts a selected profile or manufacturer-bank photo only when that exact combination is currently represented by a distributed product. Properties from different products are never combined to manufacture a profile. Adding a missing bank image retains the existing guarded catalogue fill behavior.

Processed common photos and main vehicle photos store `settings.option_dependency`:

| Mode | Used for | Validity |
| --- | --- | --- |
| `all` | Main photo, outside/inside option photos, inside-glass photo, equipment collages | The semantic option list and all/some coverage must remain unchanged. |
| `labels` | Individual equipment photos | Every selected equipment caption must still be supported by a distributed product. |
| `brand` | Manufacturer/properties photo | The exact selected manufacturer profile must still exist. |

Catalogue/client vehicle photos are independent of product options. The option signature excludes product identity, raw counts, display labels, and sorting. Adding/removing a product with equivalent options and the same all/some coverage keeps full-list photos current. Adding a new unused option preserves individual equipment photos; removing the final supporting product marks their affected captions for review. Manufacturer validity is checked independently of the full-list signature.

GET responses compute `needs_review` and `review_reasons` from current products. Saved images are not deleted or regenerated automatically. Legacy equipment/brand settings can still be checked against current products; legacy full-list photos without a dependency signature require explicit reprocessing. Removing every distributed product marks dependent photos for review and prevents processing until products are distributed again.

Processing multipart requests accept an optional `option_signature` for backward compatibility. The current frontend sends it, and an outdated value returns a conflict. The server captures dependencies before rendering. Publication takes the existing Glasses distribution advisory locks, including the analogue-propagation namespace, before the owner-group row lock; it then locks current bindings/products/targets and option values and rechecks the current context. Binding/product locks use `NO KEY UPDATE`, which blocks mutations while allowing product-offer foreign-key checks. A change during rendering leaves the previously saved output intact. Brand-bank assets and profile fields are also rechecked before publication.

Returning to the Photo tab refreshes the current context and review statuses. Previously selected labels, manufacturer properties, manual text, and upload previews remain under user control; adding a product does not silently check a newly available option.
