package services

import (
	"context"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type GlassFeaturePanelItemService struct {
	DB      ds.Provider
	Session session.Session
}

func NewGlassFeaturePanelItemService(ctx webapp.ServiceContext) any {
	return &GlassFeaturePanelItemService{
		DB:      ctx.DB,
		Session: ctx.Session,
	}
}

func RegisterGlassFeaturePanelItemService() {
	webapp.MustRegisterService(
		"GlassFeaturePanelItem",
		&GlassFeaturePanelItemService{},
		NewGlassFeaturePanelItemService,
	)
}

func (s *GlassFeaturePanelItemService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.GlassFeaturePanelItem], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.GlassFeaturePanelItem]{}, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return wmodels.CollectionResponse[*models.GlassFeaturePanelItem]{}, webapp.Internal(
			"database is not initialized",
			nil,
		)
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.GlassFeaturePanelItem{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.GlassFeaturePanelItem]{}, fmt.Errorf(
			"fetch glass feature panel layout: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.GlassFeaturePanelItem]{
		Rows: rows,
		Agg:  total,
	}, nil
}
