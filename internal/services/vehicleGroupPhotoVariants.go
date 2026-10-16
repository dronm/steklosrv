package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

type photoVariantQueryer interface {
	vehicleGroupAnalogueQueryer
	Exec(context.Context, string, ...any) (ds.ExecResult, error)
}

type photoVariantSource struct {
	BodyID               int
	SourceVariantID      int
	SourceVehicleGroupID int
	BrandName            string
	BrandNameRus         string
	ModelName            string
	ModelNameRus         string
	GenerationNum        *int
	GenerationCode       string
	RegionCode           string
	RestylingNum         int
	YearFrom             int
	YearTo               *int
	BodyTypeID           int
	BodyTypeName         string
}

type calculatedPhotoVariant struct {
	Vehicle          models.VehicleGroupPhotoVehicle
	LogicalKey       string
	SourceBodyIDs    []int
	SourceVariantIDs []int
}

type photoVariantBucket struct {
	SourceVehicleGroupID int
	BodyTypeID           int
}

// Source mutations acquire this row before their statement writes any source
// rows. Callers must use a transaction and take this lock before other group or
// source row locks. It also serializes reconciliation and slot publication.
func lockPhotoVariantSources(ctx context.Context, conn photoVariantQueryer) error {
	var revision int64
	if err := conn.QueryRow(ctx, `
		SELECT revision FROM public.vehicle_group_photo_variant_revision
		WHERE singleton FOR UPDATE
	`).Scan(&revision); err != nil {
		return fmt.Errorf("lock vehicle photo variant sources: %w", err)
	}
	return nil
}

// ensurePhotoVariants reconciles derived groups without deleting their IDs or
// photos. A caller-owned transaction retains the source lock through reads and
// writes, so a concurrent Bodies edit becomes visible on the next transaction.
func ensurePhotoVariants(ctx context.Context, conn photoVariantQueryer, groupID int, kind string) ([]models.VehicleGroupPhotoVehicle, error) {
	if groupID <= 0 || strings.TrimSpace(kind) == "" {
		return nil, webapp.BadRequest("vehicle group and glass kind are required", nil)
	}
	if err := lockPhotoVariantSources(ctx, conn); err != nil {
		return nil, err
	}
	var groupExists, kindExists bool
	if err := conn.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM public.vehicle_groups WHERE id = $1),
			EXISTS(SELECT 1 FROM public.product_kinds WHERE code = $2)
	`, groupID, kind).Scan(&groupExists, &kindExists); err != nil {
		return nil, fmt.Errorf("validate vehicle photo variant scope: %w", err)
	}
	if !groupExists {
		return nil, webapp.NotFound("vehicle group not found", map[string]any{"id": groupID})
	}
	if !kindExists {
		return nil, webapp.BadRequest("unknown glass kind", map[string]any{"glass_kind": kind})
	}

	var revision int64
	var synced *int64
	if err := conn.QueryRow(ctx, `
		SELECT state.revision, sync.source_revision
		FROM public.vehicle_group_photo_variant_revision AS state
		LEFT JOIN public.vehicle_group_photo_variant_sync AS sync
			ON sync.vehicle_group_id = $1 AND sync.glass_kind = $2
		WHERE state.singleton
	`, groupID, kind).Scan(&revision, &synced); err != nil {
		return nil, fmt.Errorf("read vehicle photo variant revision: %w", err)
	}
	if synced == nil || *synced != revision {
		sources, err := loadPhotoVariantSources(ctx, conn, groupID, kind)
		if err != nil {
			return nil, err
		}
		variants := calculatePhotoVariants(sources, kind)
		if _, err := conn.Exec(ctx, `
			UPDATE public.vehicle_group_photo_variants SET is_active = false
			WHERE vehicle_group_id = $1 AND glass_kind = $2 AND is_active
		`, groupID, kind); err != nil {
			return nil, fmt.Errorf("archive absent vehicle photo variants: %w", err)
		}
		for _, calculated := range variants {
			vehicle := calculated.Vehicle
			bodyTypeID := 0
			if vehicle.BodyTypeID != nil {
				bodyTypeID = *vehicle.BodyTypeID
			}
			if _, err := conn.Exec(ctx, `
				INSERT INTO public.vehicle_group_photo_variants (
					vehicle_group_id, glass_kind, logical_key, source_vehicle_group_id,
					source_variant_id, region_code, body_type_id, body_type_name,
					name, car_name, russian_name, year_from, year_to, restyling_nums,
					source_body_ids, source_variant_ids, signature, is_active
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,true)
				ON CONFLICT (vehicle_group_id, glass_kind, logical_key) DO UPDATE SET
					source_variant_id = EXCLUDED.source_variant_id,
					region_code = EXCLUDED.region_code,
					body_type_id = EXCLUDED.body_type_id,
					body_type_name = EXCLUDED.body_type_name,
					name = EXCLUDED.name, car_name = EXCLUDED.car_name,
					russian_name = EXCLUDED.russian_name,
					year_from = EXCLUDED.year_from, year_to = EXCLUDED.year_to,
					restyling_nums = EXCLUDED.restyling_nums,
					source_body_ids = EXCLUDED.source_body_ids,
					source_variant_ids = EXCLUDED.source_variant_ids,
					signature = EXCLUDED.signature, is_active = true, updated_at = now()
			`, groupID, kind, calculated.LogicalKey, vehicle.SourceVehicleGroupID,
				vehicle.SourceVariantID, vehicle.RegionCode, bodyTypeID, vehicle.BodyTypeName,
				vehicle.Name, vehicle.CarName, vehicle.RussianName, vehicle.YearFrom, vehicle.YearTo,
				vehicle.RestylingNums, calculated.SourceBodyIDs, calculated.SourceVariantIDs, vehicle.Signature,
			); err != nil {
				return nil, fmt.Errorf("persist vehicle photo variant %q: %w", calculated.LogicalKey, err)
			}
		}
		if _, err := conn.Exec(ctx, `
			INSERT INTO public.vehicle_group_photo_variant_sync(vehicle_group_id,glass_kind,source_revision)
			VALUES ($1,$2,$3)
			ON CONFLICT (vehicle_group_id,glass_kind) DO UPDATE SET source_revision = EXCLUDED.source_revision
		`, groupID, kind, revision); err != nil {
			return nil, fmt.Errorf("save vehicle photo variant revision: %w", err)
		}
	}
	return loadPersistedPhotoVariants(ctx, conn, groupID, kind)
}

// Live body targets supply production years and body types. A selected subgroup
// with no covered active body supplies its own years, identity and restyling;
// catalogue siblings and twins never extend the distributed applicability.
const photoVariantSourcesSQL = `
		WITH scoped_bindings AS (
			SELECT binding.id
			FROM public.product_vehicle_groups AS binding
			JOIN public.products AS product ON product.id = binding.product_id
			JOIN public.product_kinds AS kind ON kind.id = product.product_kind_id
			WHERE binding.vehicle_group_id = $1 AND kind.code = $2
		), covered_bodies AS (
			SELECT DISTINCT body.id, variant.id AS variant_id,
				body.year_from, body.year_to, body.vehicle_body_type_id
			FROM scoped_bindings AS binding
			JOIN public.product_vehicle_group_bodies AS target
				ON target.product_vehicle_group_id = binding.id
			JOIN public.vehicle_group_bodies AS body
				ON body.id = target.vehicle_group_body_id AND body.is_active
			JOIN public.vehicle_group_variants AS variant
				ON variant.id = body.vehicle_group_variant_id AND variant.is_active
			WHERE variant.vehicle_group_id = $1
		), selected_variants AS (
			SELECT DISTINCT variant.id, variant.year_from, variant.year_to
			FROM scoped_bindings AS binding
			JOIN public.product_vehicle_group_variants AS target
				ON target.product_vehicle_group_id = binding.id
			JOIN public.vehicle_group_variants AS variant
				ON variant.id = target.vehicle_group_variant_id AND variant.is_active
			WHERE variant.vehicle_group_id = $1
		), source_targets AS (
			SELECT body.id AS body_id, body.variant_id,
				body.year_from, body.year_to, body.vehicle_body_type_id
			FROM covered_bodies AS body
			UNION ALL
			SELECT 0, variant.id, variant.year_from, variant.year_to, NULL::integer
			FROM selected_variants AS variant
			WHERE NOT EXISTS (
				SELECT 1 FROM covered_bodies AS body WHERE body.variant_id = variant.id
			)
		)
		SELECT target.body_id, variant.id, source_group.id,
			COALESCE(brand.name, ''), COALESCE(brand.name_rus, ''), COALESCE(model.name, ''), COALESCE(model.name_rus, ''),
			source_group.generation_num, COALESCE(source_group.generation_code, ''),
			COALESCE(variant.region_code, ''), variant.restyling_num,
			target.year_from, target.year_to, COALESCE(target.vehicle_body_type_id, 0),
			COALESCE(NULLIF(body_type.title, ''), body_type.name, '')
		FROM source_targets AS target
		JOIN public.vehicle_group_variants AS variant ON variant.id = target.variant_id
		JOIN public.vehicle_groups AS source_group ON source_group.id = variant.vehicle_group_id AND source_group.is_active
		JOIN public.vehicle_models AS model ON model.id = source_group.vehicle_model_id
		JOIN public.vehicle_brands AS brand ON brand.id = model.vehicle_brand_id
		LEFT JOIN public.vehicle_body_types AS body_type ON body_type.id = target.vehicle_body_type_id
		WHERE source_group.id = $1
		ORDER BY source_group.id, variant.id, target.body_id
`

func loadPhotoVariantSources(ctx context.Context, conn vehicleGroupAnalogueQueryer, groupID int, kind string) ([]photoVariantSource, error) {
	rows, err := conn.Query(ctx, photoVariantSourcesSQL, groupID, kind)
	if err != nil {
		return nil, fmt.Errorf("query vehicle photo variant source bodies: %w", err)
	}
	defer rows.Close()
	sources := make([]photoVariantSource, 0)
	for rows.Next() {
		var source photoVariantSource
		if err := rows.Scan(&source.BodyID, &source.SourceVariantID, &source.SourceVehicleGroupID,
			&source.BrandName, &source.BrandNameRus, &source.ModelName, &source.ModelNameRus,
			&source.GenerationNum, &source.GenerationCode, &source.RegionCode, &source.RestylingNum,
			&source.YearFrom, &source.YearTo, &source.BodyTypeID, &source.BodyTypeName,
		); err != nil {
			return nil, fmt.Errorf("scan vehicle photo variant source: %w", err)
		}
		sources = append(sources, source)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate vehicle photo variant sources: %w", err)
	}
	return sources, nil
}

func loadPersistedPhotoVariants(ctx context.Context, conn vehicleGroupAnalogueQueryer, groupID int, kind string) ([]models.VehicleGroupPhotoVehicle, error) {
	return loadStoredPhotoVariants(ctx, conn, groupID, kind, true)
}

func loadArchivedPhotoVariants(ctx context.Context, conn vehicleGroupAnalogueQueryer, groupID int, kind string) ([]models.VehicleGroupPhotoVehicle, error) {
	return loadStoredPhotoVariants(ctx, conn, groupID, kind, false)
}

func loadStoredPhotoVariants(ctx context.Context, conn vehicleGroupAnalogueQueryer, groupID int, kind string, active bool) ([]models.VehicleGroupPhotoVehicle, error) {
	rows, err := conn.Query(ctx, `
		SELECT id, source_variant_id, source_vehicle_group_id, name, car_name,
			russian_name, year_from, year_to, glass_kind, region_code, restyling_nums,
			NULLIF(body_type_id, 0), body_type_name, signature
		FROM public.vehicle_group_photo_variants
		WHERE vehicle_group_id = $1 AND glass_kind = $2 AND is_active = $3
		ORDER BY (source_vehicle_group_id = $1) DESC, source_vehicle_group_id, region_code, body_type_id, id
	`, groupID, kind, active)
	if err != nil {
		return nil, fmt.Errorf("query persisted vehicle photo variants: %w", err)
	}
	defer rows.Close()
	vehicles := make([]models.VehicleGroupPhotoVehicle, 0)
	for rows.Next() {
		var vehicle models.VehicleGroupPhotoVehicle
		if err := rows.Scan(&vehicle.ID, &vehicle.SourceVariantID, &vehicle.SourceVehicleGroupID,
			&vehicle.Name, &vehicle.CarName, &vehicle.RussianName, &vehicle.YearFrom, &vehicle.YearTo,
			&vehicle.GlassKind, &vehicle.RegionCode, &vehicle.RestylingNums,
			&vehicle.BodyTypeID, &vehicle.BodyTypeName, &vehicle.Signature,
		); err != nil {
			return nil, fmt.Errorf("scan persisted vehicle photo variant: %w", err)
		}
		vehicles = append(vehicles, vehicle)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate persisted vehicle photo variants: %w", err)
	}
	return vehicles, nil
}

func calculatePhotoVariants(sources []photoVariantSource, kind string) []calculatedPhotoVariant {
	coveredVariants := make(map[int]bool)
	for _, source := range sources {
		if source.BodyID > 0 {
			coveredVariants[source.SourceVariantID] = true
		}
	}
	worldBuckets := make(map[photoVariantBucket]bool)
	for _, source := range sources {
		if source.BodyID == 0 && coveredVariants[source.SourceVariantID] {
			continue
		}
		bucket := photoVariantBucket{SourceVehicleGroupID: source.SourceVehicleGroupID}
		if kind != "windshield" {
			bucket.BodyTypeID = source.BodyTypeID
		}
		if canonicalPhotoVariantRegion(source.RegionCode) == "WD" {
			worldBuckets[bucket] = true
		}
	}
	variants := make(map[string]*calculatedPhotoVariant)
	seenBodies := make(map[int]bool)
	seenBodylessVariants := make(map[int]bool)
	for _, source := range sources {
		if source.BodyID > 0 {
			if seenBodies[source.BodyID] {
				continue
			}
			seenBodies[source.BodyID] = true
		} else {
			if coveredVariants[source.SourceVariantID] || seenBodylessVariants[source.SourceVariantID] {
				continue
			}
			seenBodylessVariants[source.SourceVariantID] = true
		}
		bucket := photoVariantBucket{SourceVehicleGroupID: source.SourceVehicleGroupID}
		if kind != "windshield" {
			bucket.BodyTypeID = source.BodyTypeID
		}
		region := canonicalPhotoVariantRegion(source.RegionCode)
		if worldBuckets[bucket] {
			region = "WD"
		}
		key := fmt.Sprintf("%d/%d/%s", bucket.SourceVehicleGroupID, bucket.BodyTypeID, region)
		variant, exists := variants[key]
		if !exists {
			carName := compactWhitespace(source.BrandName + " " + source.ModelName)
			if code := strings.TrimSpace(source.GenerationCode); code != "" {
				carName += " " + code
			} else if source.GenerationNum != nil {
				carName += " " + romanNumeral(*source.GenerationNum)
			}
			vehicle := models.VehicleGroupPhotoVehicle{
				SourceVariantID: source.SourceVariantID, SourceVehicleGroupID: source.SourceVehicleGroupID,
				CarName: carName, RussianName: compactWhitespace(source.BrandNameRus + " " + source.ModelNameRus),
				YearFrom: source.YearFrom, YearTo: source.YearTo, GlassKind: kind, RegionCode: region,
				RestylingNums: make([]int, 0),
			}
			if bucket.BodyTypeID > 0 {
				bodyTypeID := bucket.BodyTypeID
				vehicle.BodyTypeID, vehicle.BodyTypeName = &bodyTypeID, source.BodyTypeName
			}
			variant = &calculatedPhotoVariant{Vehicle: vehicle, LogicalKey: key}
			variants[key] = variant
		}
		vehicle := &variant.Vehicle
		if source.SourceVariantID < vehicle.SourceVariantID {
			vehicle.SourceVariantID = source.SourceVariantID
		}
		if source.YearFrom < vehicle.YearFrom {
			vehicle.YearFrom = source.YearFrom
		}
		if source.YearTo == nil || vehicle.YearTo == nil {
			vehicle.YearTo = nil
		} else if *source.YearTo > *vehicle.YearTo {
			vehicle.YearTo = source.YearTo
		}
		vehicle.RestylingNums = append(vehicle.RestylingNums, source.RestylingNum)
		if source.BodyID > 0 {
			variant.SourceBodyIDs = append(variant.SourceBodyIDs, source.BodyID)
		}
		variant.SourceVariantIDs = append(variant.SourceVariantIDs, source.SourceVariantID)
	}
	keys := make([]string, 0, len(variants))
	for key := range variants {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]calculatedPhotoVariant, 0, len(keys))
	for _, key := range keys {
		variant := variants[key]
		vehicle := &variant.Vehicle
		vehicle.RestylingNums = uniquePhotoVariantInts(vehicle.RestylingNums)
		variant.SourceBodyIDs = uniquePhotoVariantInts(variant.SourceBodyIDs)
		variant.SourceVariantIDs = uniquePhotoVariantInts(variant.SourceVariantIDs)
		parts := []string{vehicle.CarName}
		if vehicle.RussianName != "" && !strings.EqualFold(vehicle.RussianName, vehicle.CarName) {
			parts = append(parts, "/ "+vehicle.RussianName)
		}
		restylings := make([]string, 0, len(vehicle.RestylingNums))
		for _, number := range vehicle.RestylingNums {
			restylings = append(restylings, "R"+strconv.Itoa(number))
		}
		parts = append(parts, strings.Join(restylings, "+"), formatCompactYearRange(vehicle.YearFrom, vehicle.YearTo))
		if vehicle.RegionCode != "" {
			parts = append(parts, vehicle.RegionCode)
		}
		if vehicle.BodyTypeName != "" {
			parts = append(parts, vehicle.BodyTypeName)
		}
		vehicle.Name = compactWhitespace(strings.Join(parts, " "))
		vehicle.Signature = photoVariantSignature(*vehicle)
		result = append(result, *variant)
	}
	return result
}

func canonicalPhotoVariantRegion(region string) string {
	switch region = strings.ToUpper(strings.TrimSpace(region)); region {
	case "WORLD", "GLOBAL", "WD":
		return "WD"
	case "RUSSIA", "RUSSIAN", "RU":
		return "RU"
	case "CHINA", "CN":
		return "CN"
	case "JAPAN", "JP":
		return "JP"
	case "EUROPE", "EU":
		return "EU"
	case "NORTH AMERICA", "NORTH_AMERICA", "NA":
		return "NA"
	default:
		return region
	}
}

func uniquePhotoVariantInts(values []int) []int {
	sort.Ints(values)
	result := make([]int, 0, len(values))
	for _, value := range values {
		if len(result) == 0 || result[len(result)-1] != value {
			result = append(result, value)
		}
	}
	return result
}

func photoVariantSignature(vehicle models.VehicleGroupPhotoVehicle) string {
	// Source row identities are provenance, not rendered applicability. Adding a
	// redundant body does not invalidate an otherwise unchanged photo.
	data, _ := json.Marshal(struct {
		Name          string
		CarName       string
		RussianName   string
		YearFrom      int
		YearTo        *int
		GlassKind     string
		RegionCode    string
		RestylingNums []int
		BodyTypeID    *int
		BodyTypeName  string
	}{vehicle.Name, vehicle.CarName, vehicle.RussianName, vehicle.YearFrom, vehicle.YearTo,
		vehicle.GlassKind, vehicle.RegionCode, vehicle.RestylingNums, vehicle.BodyTypeID, vehicle.BodyTypeName})
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}
