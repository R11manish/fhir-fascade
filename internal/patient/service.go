package patient

import (
	"context"

	"github.com/samply/golang-fhir-models/fhir-models/fhir"
	"go.uber.org/zap"
)

type Service interface {
	Get(ctx context.Context, id int32) (fhir.Patient, error)
	Search(ctx context.Context, params SearchParams) ([]fhir.Patient, int64, error)
	Create(ctx context.Context, patient fhir.Patient) (fhir.Patient, error)
	Update(ctx context.Context, id int32, patient fhir.Patient) (fhir.Patient, error)
	Delete(ctx context.Context, id int32) error
}

type serviceImpl struct {
	repo   Repository
	logger *zap.Logger
}

func NewService(repo Repository, logger *zap.Logger) Service {
	return &serviceImpl{
		repo:   repo,
		logger: logger,
	}
}

func (s *serviceImpl) Get(ctx context.Context, id int32) (fhir.Patient, error) {
	patient, err := s.repo.Get(ctx, id)
	if err != nil {
		return fhir.Patient{}, err
	}
	return ToFHIR(patient), nil
}

func (s *serviceImpl) Search(ctx context.Context, params SearchParams) ([]fhir.Patient, int64, error) {
	patients, total, err := s.repo.Search(ctx, params)
	if err != nil {
		return nil, 0, err
	}

	result := make([]fhir.Patient, len(patients))
	for i, p := range patients {
		result[i] = ToFHIR(p)
	}

	return result, total, nil
}

func (s *serviceImpl) Create(ctx context.Context, patient fhir.Patient) (fhir.Patient, error) {
	input := FromFHIR(patient)
	params := ToCreateParams(input)

	created, err := s.repo.Create(ctx, params)
	if err != nil {
		return fhir.Patient{}, err
	}

	s.logger.Info("Created patient", zap.Int32("id", created.ID))
	return ToFHIR(created), nil
}

func (s *serviceImpl) Update(ctx context.Context, id int32, patient fhir.Patient) (fhir.Patient, error) {
	input := FromFHIR(patient)
	params := ToUpdateParams(id, input)

	updated, err := s.repo.Update(ctx, params)
	if err != nil {
		return fhir.Patient{}, err
	}

	s.logger.Info("Updated patient", zap.Int32("id", id))
	return ToFHIR(updated), nil
}

func (s *serviceImpl) Delete(ctx context.Context, id int32) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	s.logger.Info("Deleted patient", zap.Int32("id", id))
	return nil
}
