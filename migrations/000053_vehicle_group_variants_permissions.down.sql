BEGIN;

DELETE FROM role_permissions
WHERE permission_code IN (
	'vehicleGroupVariant.create',
	'vehicleGroupVariant.list',
	'vehicleGroupVariant.detail',
	'vehicleGroupVariant.update',
	'vehicleGroupVariant.delete',
	'vehicleGroupVariant.merge',
	'vehicleGroupBody.create',
	'vehicleGroupBody.list',
	'vehicleGroupBody.detail',
	'vehicleGroupBody.update',
	'vehicleGroupBody.delete',
	'vehicleGroupVariantTwin.create',
	'vehicleGroupVariantTwin.list',
	'vehicleGroupVariantTwin.detail',
	'vehicleGroupVariantTwin.update',
	'vehicleGroupVariantTwin.delete'
);

DELETE FROM permissions
WHERE code IN (
	'vehicleGroupVariant.create',
	'vehicleGroupVariant.list',
	'vehicleGroupVariant.detail',
	'vehicleGroupVariant.update',
	'vehicleGroupVariant.delete',
	'vehicleGroupVariant.merge',
	'vehicleGroupBody.create',
	'vehicleGroupBody.list',
	'vehicleGroupBody.detail',
	'vehicleGroupBody.update',
	'vehicleGroupBody.delete',
	'vehicleGroupVariantTwin.create',
	'vehicleGroupVariantTwin.list',
	'vehicleGroupVariantTwin.detail',
	'vehicleGroupVariantTwin.update',
	'vehicleGroupVariantTwin.delete'
);

COMMIT;
