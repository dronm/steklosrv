package services

import (
	"context"
	"strings"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

// Flatten the same expanded list used by Bodies. Multiple paths through the
// twin graph and identical descriptions produce one block. The lowest body ID
// chooses a deterministic identity when separate rows describe the same car.
func distinctPhotoVehicles(analogues []models.VehicleGroupBodyAnalogue) []models.VehicleGroupPhotoVehicle {
	vehicles := make([]models.VehicleGroupPhotoVehicle, 0)
	positions := make(map[string]int)
	for _, analogue := range analogues {
		for _, vehicle := range analogue.PhotoVehicles {
			key := strings.ToLower(vehicle.Name)
			if position, exists := positions[key]; exists {
				if vehicle.ID < vehicles[position].ID {
					vehicles[position] = vehicle
				}
				continue
			}
			positions[key] = len(vehicles)
			vehicles = append(vehicles, vehicle)
		}
	}
	return vehicles
}

func requirePhotoVehicle(ctx context.Context, conn vehicleGroupAnalogueQueryer, groupID, vehicleID int) error {
	analogues, err := loadVehicleGroupBodyAnalogues(ctx, conn, groupID)
	if err != nil {
		return err
	}
	for _, vehicle := range distinctPhotoVehicles(analogues) {
		if vehicle.ID == vehicleID {
			return nil
		}
	}
	return webapp.NotFound("vehicle is not in the current Bodies analogue list", map[string]any{"vehicle_id": vehicleID})
}

const photoVehicleGraphLocksSQL = `
	WITH RECURSIVE connected(id) AS (
		SELECT id FROM public.vehicle_group_variants WHERE vehicle_group_id = $1
		UNION
		SELECT CASE WHEN t.variant_id_a = c.id THEN t.variant_id_b ELSE t.variant_id_a END
		FROM connected c JOIN public.vehicle_group_variant_twins t
			ON t.variant_id_a = c.id OR t.variant_id_b = c.id
	)
	SELECT t.variant_id_a FROM public.vehicle_group_variant_twins t
	WHERE t.variant_id_a IN (SELECT id FROM connected)
		OR t.variant_id_b IN (SELECT id FROM connected)
	ORDER BY t.variant_id_a, t.variant_id_b
	FOR SHARE OF t
`
