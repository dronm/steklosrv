CREATE OR REPLACE FUNCTION public.deploy_updates_notify_insert()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	PERFORM pg_notify(
		'DeployUpdate.Insert',
		json_build_object(
			'input',
				json_build_object(
					'keys',
						json_build_object(
							'id',
							NEW.id
						),
					'updated_at',
						NEW.updated_at
				),
			'result',
				json_build_object(
					'rows_affected',
					1
				),
			'query_id',
				'deploy-update-trigger'
		)::text
	);

	RETURN NEW;
END;
$$;

