BEGIN;

WITH required(permission_code) AS (
	VALUES
		('marketPlace.create'),
		('marketPlace.list'),
		('marketPlace.detail'),
		('marketPlace.update'),
		('marketPlace.delete'),

		('marketPlaceTemplate.create'),
		('marketPlaceTemplate.list'),
		('marketPlaceTemplate.detail'),
		('marketPlaceTemplate.update'),
		('marketPlaceTemplate.delete'),

		('catalogueGroup.create'),
		('catalogueGroup.list'),
		('catalogueGroup.detail'),
		('catalogueGroup.update'),
		('catalogueGroup.delete'),

		('catalogueItem.create'),
		('catalogueItem.list'),
		('catalogueItem.detail'),
		('catalogueItem.update'),
		('catalogueItem.delete'),

		('textBlock.create'),
		('textBlock.list'),
		('textBlock.detail'),
		('textBlock.update'),
		('textBlock.delete'),

		('popularityType.create'),
		('popularityType.list'),
		('popularityType.detail'),
		('popularityType.update'),
		('popularityType.delete'),

		('vehicleType.create'),
		('vehicleType.list'),
		('vehicleType.detail'),
		('vehicleType.update'),
		('vehicleType.delete'),

		('vehicleBrand.create'),
		('vehicleBrand.list'),
		('vehicleBrand.detail'),
		('vehicleBrand.update'),
		('vehicleBrand.delete'),

		('vehicleModel.create'),
		('vehicleModel.list'),
		('vehicleModel.detail'),
		('vehicleModel.update'),
		('vehicleModel.delete'),

		('vehicleBodyType.create'),
		('vehicleBodyType.list'),
		('vehicleBodyType.detail'),
		('vehicleBodyType.update'),
		('vehicleBodyType.delete'),

		('vehicleBodyDoor.create'),
		('vehicleBodyDoor.list'),
		('vehicleBodyDoor.detail'),
		('vehicleBodyDoor.update'),
		('vehicleBodyDoor.delete'),

		('vehiclePriceCategory.create'),
		('vehiclePriceCategory.list'),
		('vehiclePriceCategory.detail'),
		('vehiclePriceCategory.update'),
		('vehiclePriceCategory.delete'),

		('vehicleModelGeneration.create'),
		('vehicleModelGeneration.list'),
		('vehicleModelGeneration.detail'),
		('vehicleModelGeneration.update'),
		('vehicleModelGeneration.delete'),

		('vehicleBody.create'),
		('vehicleBody.list'),
		('vehicleBody.detail'),
		('vehicleBody.update'),
		('vehicleBody.delete')
)
DELETE FROM role_permissions rp
USING required
WHERE
	rp.role_id = 'admin'
	AND rp.permission_code = required.permission_code;

WITH required(permission_code) AS (
	VALUES
		('marketPlace.create'),
		('marketPlace.list'),
		('marketPlace.detail'),
		('marketPlace.update'),
		('marketPlace.delete'),

		('marketPlaceTemplate.create'),
		('marketPlaceTemplate.list'),
		('marketPlaceTemplate.detail'),
		('marketPlaceTemplate.update'),
		('marketPlaceTemplate.delete'),

		('catalogueGroup.create'),
		('catalogueGroup.list'),
		('catalogueGroup.detail'),
		('catalogueGroup.update'),
		('catalogueGroup.delete'),

		('catalogueItem.create'),
		('catalogueItem.list'),
		('catalogueItem.detail'),
		('catalogueItem.update'),
		('catalogueItem.delete'),

		('textBlock.create'),
		('textBlock.list'),
		('textBlock.detail'),
		('textBlock.update'),
		('textBlock.delete'),

		('popularityType.create'),
		('popularityType.list'),
		('popularityType.detail'),
		('popularityType.update'),
		('popularityType.delete'),

		('vehicleType.create'),
		('vehicleType.list'),
		('vehicleType.detail'),
		('vehicleType.update'),
		('vehicleType.delete'),

		('vehicleBrand.create'),
		('vehicleBrand.list'),
		('vehicleBrand.detail'),
		('vehicleBrand.update'),
		('vehicleBrand.delete'),

		('vehicleModel.create'),
		('vehicleModel.list'),
		('vehicleModel.detail'),
		('vehicleModel.update'),
		('vehicleModel.delete'),

		('vehicleBodyType.create'),
		('vehicleBodyType.list'),
		('vehicleBodyType.detail'),
		('vehicleBodyType.update'),
		('vehicleBodyType.delete'),

		('vehicleBodyDoor.create'),
		('vehicleBodyDoor.list'),
		('vehicleBodyDoor.detail'),
		('vehicleBodyDoor.update'),
		('vehicleBodyDoor.delete'),

		('vehiclePriceCategory.create'),
		('vehiclePriceCategory.list'),
		('vehiclePriceCategory.detail'),
		('vehiclePriceCategory.update'),
		('vehiclePriceCategory.delete'),

		('vehicleModelGeneration.create'),
		('vehicleModelGeneration.list'),
		('vehicleModelGeneration.detail'),
		('vehicleModelGeneration.update'),
		('vehicleModelGeneration.delete'),

		('vehicleBody.create'),
		('vehicleBody.list'),
		('vehicleBody.detail'),
		('vehicleBody.update'),
		('vehicleBody.delete')
)
DELETE FROM permissions p
USING required
WHERE
	p.code = required.permission_code
	AND NOT EXISTS (
		SELECT
			1
		FROM role_permissions rp
		WHERE rp.permission_code = p.code
	);
COMMIT;
