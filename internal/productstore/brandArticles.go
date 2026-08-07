package productstore

import (
	"context"
	"fmt"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productresolver"
)

// SyncParsedBrandArticles rebuilds parser-owned rows and never changes rows
// created or claimed by a user.
func SyncParsedBrandArticles(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	candidate productresolver.Candidate,
) error {
	if candidate.ProductSource != models.ProductSourceAgcCatalogue {
		return nil
	}
	if productID <= 0 {
		return fmt.Errorf("product id is required")
	}

	articleNum := strings.TrimSpace(candidate.ArticleNum)
	if articleNum == "" {
		return fmt.Errorf("AGC product article number is required")
	}

	if _, err := conn.Exec(
		ctx,
		`
			DELETE FROM public.product_brand_articles
			WHERE product_id = $1
				AND source = 'parsed'
		`,
		productID,
	); err != nil {
		return fmt.Errorf("clear parsed brand articles for product %d: %w", productID, err)
	}

	if _, err := conn.Exec(
		ctx,
		`
			INSERT INTO public.product_brand_articles (
				product_id,
				product_brand_id,
				article_num,
				source
			)
			VALUES ($1, $2, $3, 'parsed')
			ON CONFLICT (product_id, product_brand_id, article_num) DO NOTHING
		`,
		productID,
		candidate.ProductBrandID,
		articleNum,
	); err != nil {
		return fmt.Errorf("store parsed current-brand article for product %d: %w", productID, err)
	}

	if _, err := conn.Exec(
		ctx,
		`
			WITH default_brand AS (
				SELECT brand.id
				FROM public.product_brands AS brand
				WHERE brand.code IN (
					'FYG',
					'Pilkington',
					'Sekurit',
					'Glavista'
				)
			)
			INSERT INTO public.product_brand_articles (
				product_id,
				product_brand_id,
				article_num,
				source
			)
			SELECT
				$1,
				default_brand.id,
				NULL,
				'parsed'
			FROM default_brand
			WHERE NOT EXISTS (
				SELECT 1
				FROM public.product_brand_articles AS article
				WHERE article.product_id = $1
					AND article.product_brand_id = default_brand.id
			)
			ON CONFLICT DO NOTHING
		`,
		productID,
	); err != nil {
		return fmt.Errorf("prepare parsed default brand articles for product %d: %w", productID, err)
	}

	return nil
}
