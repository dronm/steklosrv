package services

import (
	"context"
	"fmt"
	"sort"

	"github.com/dronm/steklomarket/internal/models"
)

type siteCardBinding struct {
	Offer   models.SiteCardOffer
	Targets []models.SiteCardCoverageTarget
}

// Effective targets are the live distributed snapshot, not every body currently
// in the catalogue and not the recursively connected analogue groups. Fallback
// subgroup intervals are evaluated per binding, so a different product's body
// targets cannot silently expand this product's applicability.
const siteCardBindingTargetsSQL = `
	WITH scoped_bindings AS (
		SELECT binding.id, product.id AS product_id, product.article_num,
			COALESCE(brand.name, '') AS brand_name, COALESCE(brand.code, '') AS brand_code,
			product.is_active, offer.id AS product_offer_id, offer.is_active AS offer_is_active
		FROM public.product_vehicle_groups AS binding
		JOIN public.products AS product ON product.id = binding.product_id
		JOIN public.product_kinds AS kind ON kind.id = product.product_kind_id
		LEFT JOIN public.product_brands AS brand ON brand.id = product.product_brand_id
		LEFT JOIN public.product_offers AS offer ON offer.product_vehicle_group_id = binding.id
		WHERE binding.vehicle_group_id = $1 AND kind.code = $2
	), covered_bodies AS (
		SELECT binding.id AS binding_id, body.id AS body_id,
			variant.id AS variant_id, body.year_from, body.year_to, body.vehicle_body_type_id
		FROM scoped_bindings AS binding
		JOIN public.product_vehicle_group_bodies AS target
			ON target.product_vehicle_group_id = binding.id
		JOIN public.vehicle_group_bodies AS body
			ON body.id = target.vehicle_group_body_id AND body.is_active
		JOIN public.vehicle_group_variants AS variant
			ON variant.id = body.vehicle_group_variant_id AND variant.is_active
		WHERE variant.vehicle_group_id = $1
	), selected_variants AS (
		SELECT binding.id AS binding_id, variant.id AS variant_id,
			variant.year_from, variant.year_to
		FROM scoped_bindings AS binding
		JOIN public.product_vehicle_group_variants AS target
			ON target.product_vehicle_group_id = binding.id
		JOIN public.vehicle_group_variants AS variant
			ON variant.id = target.vehicle_group_variant_id AND variant.is_active
		WHERE variant.vehicle_group_id = $1
	), source_targets AS (
		SELECT body.binding_id, body.body_id, body.variant_id,
			body.year_from, body.year_to, body.vehicle_body_type_id
		FROM covered_bodies AS body
		UNION ALL
		SELECT variant.binding_id, NULL::integer, variant.variant_id,
			variant.year_from, variant.year_to, NULL::integer
		FROM selected_variants AS variant
		WHERE NOT EXISTS (
			SELECT 1 FROM covered_bodies AS body
			WHERE body.binding_id = variant.binding_id AND body.variant_id = variant.variant_id
		)
	)
	SELECT binding.id, binding.product_offer_id, binding.product_id, binding.article_num,
		binding.brand_name, binding.brand_code, binding.is_active, binding.offer_is_active,
		target.body_id, target.variant_id, COALESCE(variant.region_code, ''), variant.restyling_num,
		target.year_from, target.year_to, target.vehicle_body_type_id,
		COALESCE(NULLIF(body_type.title, ''), body_type.name, '')
	FROM source_targets AS target
	JOIN scoped_bindings AS binding ON binding.id = target.binding_id
	JOIN public.vehicle_group_variants AS variant ON variant.id = target.variant_id
	JOIN public.vehicle_groups AS source_group
		ON source_group.id = variant.vehicle_group_id AND source_group.is_active
	LEFT JOIN public.vehicle_body_types AS body_type ON body_type.id = target.vehicle_body_type_id
	WHERE source_group.id = $1
	ORDER BY binding.id, target.variant_id, target.body_id NULLS FIRST
`

func loadSiteCardBindingTargets(ctx context.Context, conn vehicleGroupAnalogueQueryer, groupID int, kind string) ([]siteCardBinding, error) {
	rows, err := conn.Query(ctx, siteCardBindingTargetsSQL, groupID, kind)
	if err != nil {
		return nil, fmt.Errorf("query site card distributed product targets: %w", err)
	}
	defer rows.Close()
	bindings := make([]siteCardBinding, 0)
	indexes := make(map[int]int)
	for rows.Next() {
		var offer models.SiteCardOffer
		var target models.SiteCardCoverageTarget
		if err := rows.Scan(&offer.BindingID, &offer.ProductOfferID, &offer.ProductID,
			&offer.Article, &offer.BrandName, &offer.BrandCode, &offer.IsActive, &offer.OfferIsActive,
			&target.BodyID, &target.SubgroupID, &target.RegionCode, &target.RestylingNum,
			&target.YearFrom, &target.YearTo, &target.BodyTypeID, &target.BodyTypeName,
		); err != nil {
			return nil, fmt.Errorf("scan site card distributed product target: %w", err)
		}
		index, exists := indexes[offer.BindingID]
		if !exists {
			offer.Coverage = make([]models.SiteCardCoverageTarget, 0)
			offer.Texts = make([]models.SiteCardOfferText, 0)
			offer.Diagnostics = make([]models.SiteCardDiagnostic, 0)
			index = len(bindings)
			indexes[offer.BindingID] = index
			bindings = append(bindings, siteCardBinding{
				Offer: offer, Targets: make([]models.SiteCardCoverageTarget, 0),
			})
		}
		bindings[index].Targets = append(bindings[index].Targets, target)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate site card distributed product targets: %w", err)
	}
	return bindings, nil
}

// Full coverage means every concrete source body or fallback subgroup of this
// Photos variant is explicitly present in this binding's effective targets.
// Equal labels, overlapping years and worldwide regions never replace IDs.
func matchSiteCardBindings(kind string, coverage []models.SiteCardCoverageTarget, bindings []siteCardBinding) []models.SiteCardOffer {
	result := make([]models.SiteCardOffer, 0)
	if len(coverage) == 0 {
		return result
	}
	sourceKeys := make(map[string]bool, len(coverage))
	subgroupBodies := make(map[int][]models.SiteCardCoverageTarget)
	for _, target := range coverage {
		sourceKeys[siteCardCoverageKey(target)] = true
		if target.BodyID != nil {
			subgroupBodies[target.SubgroupID] = append(subgroupBodies[target.SubgroupID], target)
		}
	}
	for _, binding := range bindings {
		offer := binding.Offer
		offer.Coverage = make([]models.SiteCardCoverageTarget, 0)
		offer.Diagnostics = append([]models.SiteCardDiagnostic{}, binding.Offer.Diagnostics...)
		if offer.Texts == nil {
			offer.Texts = make([]models.SiteCardOfferText, 0)
		}
		covered := make(map[string]bool)
		retained := make(map[string]bool)
		unspecifiedBodies := false
		for _, target := range binding.Targets {
			key := siteCardCoverageKey(target)
			exact := sourceKeys[key]
			matches := exact
			if !exact && kind == "windshield" && target.BodyID == nil {
				for _, body := range subgroupBodies[target.SubgroupID] {
					if siteCardCoverageYearsOverlap(target, body) {
						matches = true
						unspecifiedBodies = true
						break
					}
				}
			}
			if !matches {
				continue
			}
			if exact {
				covered[key] = true
			}
			if !retained[key] {
				retained[key] = true
				offer.Coverage = append(offer.Coverage, target)
			}
		}
		if len(offer.Coverage) == 0 {
			continue
		}
		offer.CoverageStatus = "partial"
		if len(covered) == len(sourceKeys) {
			offer.CoverageStatus = "full"
		}
		if unspecifiedBodies {
			offer.Diagnostics = append(offer.Diagnostics, models.SiteCardDiagnostic{
				Code:    "subgroup_body_coverage_unspecified",
				Message: "Selected windshield subgroup has no distributed body targets; its own years are retained without claiming all bodies of this card.",
			})
		}
		result = append(result, offer)
	}
	sort.SliceStable(result, func(left, right int) bool {
		return result[left].BindingID < result[right].BindingID
	})
	return result
}

func siteCardCoverageKey(target models.SiteCardCoverageTarget) string {
	if target.BodyID != nil {
		return fmt.Sprintf("body:%d", *target.BodyID)
	}
	return fmt.Sprintf("subgroup:%d", target.SubgroupID)
}

func siteCardCoverageYearsOverlap(left, right models.SiteCardCoverageTarget) bool {
	return (left.YearTo == nil || *left.YearTo >= right.YearFrom) &&
		(right.YearTo == nil || *right.YearTo >= left.YearFrom)
}
