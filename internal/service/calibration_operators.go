package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

func (s *Service) RegisterCalibrationOperator(ctx context.Context, meta RequestMeta, name string, role domain.CalibrationOperatorRole) (domain.CalibrationOperator, error) {
	calibration_operator := domain.CalibrationOperator{ID: uuid.NewString(), Name: name, Role: role}
	if err := calibration_operator.Validate(); err != nil {
		return domain.CalibrationOperator{}, err
	}
	repo, ok := s.repo.(interface {
		CreateCalibrationOperatorOutsideTransaction(context.Context, domain.CalibrationOperator) error
	})
	if !ok {
		return domain.CalibrationOperator{}, fmt.Errorf("calibration_operator repository unavailable")
	}
	if err := repo.CreateCalibrationOperatorOutsideTransaction(ctx, calibration_operator); err != nil {
		return domain.CalibrationOperator{}, fmt.Errorf("register calibration_operator: %w", err)
	}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		return tx.WriteAudit(ctx, audit(meta, "calibration_operator", calibration_operator.ID, "create", "success", nil))
	})
	if err != nil {
		return domain.CalibrationOperator{}, err
	}
	return calibration_operator, nil
}

func (s *Service) LoadCalibrationOperator(ctx context.Context, id string) (domain.CalibrationOperator, error) {
	if repo, ok := s.repo.(interface {
		GetCalibrationOperator(context.Context, string) (domain.CalibrationOperator, error)
	}); ok {
		return repo.GetCalibrationOperator(ctx, id)
	}
	return domain.CalibrationOperator{}, fmt.Errorf("calibration_operator repository unavailable")
}

var _ repository.Repository = (*repository.Postgres)(nil)
