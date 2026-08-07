package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type VehicleGroupProductDistributionService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleGroupProductDistributionService(ctx webapp.ServiceContext) any {
	return &VehicleGroupProductDistributionService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleGroupProductDistributionService() {
	webapp.MustRegisterService(
		"VehicleGroupProductDistribution",
		&VehicleGroupProductDistributionService{},
		NewVehicleGroupProductDistributionService,
	)
}

func (s *VehicleGroupProductDistributionService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.VehicleGroupProductDistributionList], error) {
	if err := s.requireSessionAndDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupProductDistributionList]{}, err
	}

	if len(params.Sorter) == 0 {
		params.Sorter = []modelbind.CollectionSorter{
			{Field: "created_at", Direct: modelbind.SortParDesc},
			{Field: "id", Direct: modelbind.SortParDesc},
		}
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.VehicleGroupProductDistributionList{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupProductDistributionList]{}, fmt.Errorf(
			"fetch vehicle group product distributions: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.VehicleGroupProductDistributionList]{Rows: rows, Agg: total}, nil
}

func (s *VehicleGroupProductDistributionService) Detail(
	ctx context.Context,
	id int,
) (*models.VehicleGroupProductDistributionList, error) {
	if err := s.requireSessionAndDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicle group product distribution id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.VehicleGroupProductDistributionKey{ID: id},
		&models.VehicleGroupProductDistributionList{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle group product distribution not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicle group product distribution %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleGroupProductDistributionService) requireSessionAndDB() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}
	return nil
}
