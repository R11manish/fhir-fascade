package observation

import (
	"context"
	"fmt"

	"github.com/samply/golang-fhir-models/fhir-models/fhir"
	"go.uber.org/zap"
)

type Service interface {
	Get(ctx context.Context, id string) (fhir.Observation, error)
	Search(ctx context.Context, params ServiceSearchParams) ([]fhir.Observation, int64, error)
	Create(ctx context.Context, obs fhir.Observation) (fhir.Observation, error)
	Update(ctx context.Context, id string, obs fhir.Observation) (fhir.Observation, error)
	Delete(ctx context.Context, id string) error
}

type ServiceSearchParams struct {
	PatientID *int32
	Code      *string
	Date      *string
	Limit     int32
	Offset    int32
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

func (s *serviceImpl) Get(ctx context.Context, id string) (fhir.Observation, error) {
	obsType, numericID, err := ParseObservationID(id)
	if err != nil {
		return fhir.Observation{}, err
	}

	switch obsType {
	case ObsTypeBloodPressure:
		bp, err := s.repo.GetBloodPressure(ctx, int32(numericID))
		if err != nil {
			return fhir.Observation{}, err
		}
		return BloodPressureToFHIR(bp), nil

	case ObsTypeHeartRate:
		hr, err := s.repo.GetHeartRate(ctx, int32(numericID))
		if err != nil {
			return fhir.Observation{}, err
		}
		return HeartRateToFHIR(hr), nil

	default:
		return fhir.Observation{}, fmt.Errorf("unknown observation type: %s", obsType)
	}
}

func (s *serviceImpl) Search(ctx context.Context, params ServiceSearchParams) ([]fhir.Observation, int64, error) {
	var results []fhir.Observation
	var total int64

	searchBP := params.Code == nil || *params.Code == BloodPressurePanelCode
	searchHR := params.Code == nil || *params.Code == HeartRateCode

	repoParams := SearchParams{
		PatientID: params.PatientID,
		Limit:     params.Limit,
		Offset:    params.Offset,
	}

	if params.Date != nil {
		// Parse date if provided
		// For simplicity, we'll skip date filtering in combined search
		// A more complex implementation would handle this properly
	}

	if searchBP {
		bps, bpCount, err := s.repo.SearchBloodPressures(ctx, repoParams)
		if err != nil {
			return nil, 0, err
		}
		for _, bp := range bps {
			results = append(results, BloodPressureToFHIR(bp))
		}
		total += bpCount
	}

	if searchHR {
		hrs, hrCount, err := s.repo.SearchHeartRates(ctx, repoParams)
		if err != nil {
			return nil, 0, err
		}
		for _, hr := range hrs {
			results = append(results, HeartRateToFHIR(hr))
		}
		total += hrCount
	}

	return results, total, nil
}

func (s *serviceImpl) Create(ctx context.Context, obs fhir.Observation) (fhir.Observation, error) {
	obsType, err := GetObservationType(obs)
	if err != nil {
		return fhir.Observation{}, err
	}

	switch obsType {
	case ObsTypeBloodPressure:
		input, err := BloodPressureFromFHIR(obs)
		if err != nil {
			return fhir.Observation{}, err
		}
		params := ToCreateBloodPressureParams(input)
		created, err := s.repo.CreateBloodPressure(ctx, params)
		if err != nil {
			return fhir.Observation{}, err
		}
		s.logger.Info("Created blood pressure observation", zap.Int32("id", created.ID))
		return BloodPressureToFHIR(created), nil

	case ObsTypeHeartRate:
		input, err := HeartRateFromFHIR(obs)
		if err != nil {
			return fhir.Observation{}, err
		}
		params := ToCreateHeartRateParams(input)
		created, err := s.repo.CreateHeartRate(ctx, params)
		if err != nil {
			return fhir.Observation{}, err
		}
		s.logger.Info("Created heart rate observation", zap.Int32("id", created.ID))
		return HeartRateToFHIR(created), nil

	default:
		return fhir.Observation{}, fmt.Errorf("unsupported observation type: %s", obsType)
	}
}

func (s *serviceImpl) Update(ctx context.Context, id string, obs fhir.Observation) (fhir.Observation, error) {
	obsType, numericID, err := ParseObservationID(id)
	if err != nil {
		return fhir.Observation{}, err
	}

	incomingType, err := GetObservationType(obs)
	if err != nil {
		return fhir.Observation{}, err
	}

	if obsType != incomingType {
		return fhir.Observation{}, fmt.Errorf("observation type mismatch: ID indicates %s but resource is %s", obsType, incomingType)
	}

	switch obsType {
	case ObsTypeBloodPressure:
		input, err := BloodPressureFromFHIR(obs)
		if err != nil {
			return fhir.Observation{}, err
		}
		params := ToUpdateBloodPressureParams(int32(numericID), input)
		updated, err := s.repo.UpdateBloodPressure(ctx, params)
		if err != nil {
			return fhir.Observation{}, err
		}
		s.logger.Info("Updated blood pressure observation", zap.Int32("id", int32(numericID)))
		return BloodPressureToFHIR(updated), nil

	case ObsTypeHeartRate:
		input, err := HeartRateFromFHIR(obs)
		if err != nil {
			return fhir.Observation{}, err
		}
		params := ToUpdateHeartRateParams(int32(numericID), input)
		updated, err := s.repo.UpdateHeartRate(ctx, params)
		if err != nil {
			return fhir.Observation{}, err
		}
		s.logger.Info("Updated heart rate observation", zap.Int32("id", int32(numericID)))
		return HeartRateToFHIR(updated), nil

	default:
		return fhir.Observation{}, fmt.Errorf("unknown observation type: %s", obsType)
	}
}

func (s *serviceImpl) Delete(ctx context.Context, id string) error {
	obsType, numericID, err := ParseObservationID(id)
	if err != nil {
		return err
	}

	switch obsType {
	case ObsTypeBloodPressure:
		if err := s.repo.DeleteBloodPressure(ctx, int32(numericID)); err != nil {
			return err
		}
		s.logger.Info("Deleted blood pressure observation", zap.Int32("id", int32(numericID)))
		return nil

	case ObsTypeHeartRate:
		if err := s.repo.DeleteHeartRate(ctx, int32(numericID)); err != nil {
			return err
		}
		s.logger.Info("Deleted heart rate observation", zap.Int32("id", int32(numericID)))
		return nil

	default:
		return fmt.Errorf("unknown observation type: %s", obsType)
	}
}
