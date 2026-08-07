CREATE TABLE IF NOT EXISTS public.vehicle_group_vehicles (
	vehicle_group_id int NOT NULL,
	vehicle_id int NOT NULL,
	is_active boolean DEFAULT TRUE,
	created_at timestamp without time zone NOT NULL DEFAULT now(),
	updated_at timestamp without time zone NOT NULL DEFAULT now(),
	PRIMARY KEY (vehicle_group_id, vehicle_id),
	CONSTRAINT fk_vehicle_group_vehicles_group FOREIGN KEY (vehicle_group_id) 
		REFERENCES vehicle_groups(id) ON DELETE CASCADE,
	CONSTRAINT fk_vehicle_group_vehicles_vehicle FOREIGN KEY (vehicle_id) 
		REFERENCES vehicles(id) ON DELETE CASCADE
);
