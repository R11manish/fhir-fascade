package observation

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/medblocks/fhir-facade/db/generated"
)

var ErrNotFound = errors.New("observation not found")

type Repository interface {
	GetBloodPressure(ctx context.Context, id int32) (db.BloodPressure, error)
	GetHeartRate(ctx context.Context, id int32) (db.HeartRate, error)

	SearchBloodPressures(ctx context.Context, params SearchParams) ([]db.BloodPressure, int64, error)
	SearchHeartRates(ctx context.Context, params SearchParams) ([]db.HeartRate, int64, error)

	CreateBloodPressure(ctx context.Context, params db.CreateBloodPressureParams) (db.BloodPressure, error)
	CreateHeartRate(ctx context.Context, params db.CreateHeartRateParams) (db.HeartRate, error)

	UpdateBloodPressure(ctx context.Context, params db.UpdateBloodPressureParams) (db.BloodPressure, error)
	UpdateHeartRate(ctx context.Context, params db.UpdateHeartRateParams) (db.HeartRate, error)

	DeleteBloodPressure(ctx context.Context, id int32) error
	DeleteHeartRate(ctx context.Context, id int32) error
}

type SearchParams struct {
	PatientID *int32
	Date      *time.Time
	Limit     int32
	Offset    int32
}

type repositoryImpl struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repositoryImpl{
		pool:    pool,
		queries: db.New(pool),
	}
}

func (r *repositoryImpl) GetBloodPressure(ctx context.Context, id int32) (db.BloodPressure, error) {
	bp, err := r.queries.GetBloodPressure(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.BloodPressure{}, ErrNotFound
		}
		return db.BloodPressure{}, err
	}
	return bp, nil
}

func (r *repositoryImpl) GetHeartRate(ctx context.Context, id int32) (db.HeartRate, error) {
	hr, err := r.queries.GetHeartRate(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.HeartRate{}, ErrNotFound
		}
		return db.HeartRate{}, err
	}
	return hr, nil
}

func (r *repositoryImpl) SearchBloodPressures(ctx context.Context, params SearchParams) ([]db.BloodPressure, int64, error) {
	searchParams := db.SearchBloodPressuresParams{
		Limit:  params.Limit,
		Offset: params.Offset,
	}
	countParams := db.CountSearchBloodPressuresParams{}

	if params.PatientID != nil {
		searchParams.Column1 = *params.PatientID
		countParams.Column1 = *params.PatientID
	}

	if params.Date != nil {
		searchParams.Column2 = pgtype.Date{Time: *params.Date, Valid: true}
		countParams.Column2 = pgtype.Date{Time: *params.Date, Valid: true}
	}

	bps, err := r.queries.SearchBloodPressures(ctx, searchParams)
	if err != nil {
		return nil, 0, err
	}

	count, err := r.queries.CountSearchBloodPressures(ctx, countParams)
	if err != nil {
		return nil, 0, err
	}

	return bps, count, nil
}

func (r *repositoryImpl) SearchHeartRates(ctx context.Context, params SearchParams) ([]db.HeartRate, int64, error) {
	searchParams := db.SearchHeartRatesParams{
		Limit:  params.Limit,
		Offset: params.Offset,
	}
	countParams := db.CountSearchHeartRatesParams{}

	if params.PatientID != nil {
		searchParams.Column1 = *params.PatientID
		countParams.Column1 = *params.PatientID
	}

	if params.Date != nil {
		searchParams.Column2 = pgtype.Date{Time: *params.Date, Valid: true}
		countParams.Column2 = pgtype.Date{Time: *params.Date, Valid: true}
	}

	hrs, err := r.queries.SearchHeartRates(ctx, searchParams)
	if err != nil {
		return nil, 0, err
	}

	count, err := r.queries.CountSearchHeartRates(ctx, countParams)
	if err != nil {
		return nil, 0, err
	}

	return hrs, count, nil
}

func (r *repositoryImpl) CreateBloodPressure(ctx context.Context, params db.CreateBloodPressureParams) (db.BloodPressure, error) {
	return r.queries.CreateBloodPressure(ctx, params)
}

func (r *repositoryImpl) CreateHeartRate(ctx context.Context, params db.CreateHeartRateParams) (db.HeartRate, error) {
	return r.queries.CreateHeartRate(ctx, params)
}

func (r *repositoryImpl) UpdateBloodPressure(ctx context.Context, params db.UpdateBloodPressureParams) (db.BloodPressure, error) {
	bp, err := r.queries.UpdateBloodPressure(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.BloodPressure{}, ErrNotFound
		}
		return db.BloodPressure{}, err
	}
	return bp, nil
}

func (r *repositoryImpl) UpdateHeartRate(ctx context.Context, params db.UpdateHeartRateParams) (db.HeartRate, error) {
	hr, err := r.queries.UpdateHeartRate(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.HeartRate{}, ErrNotFound
		}
		return db.HeartRate{}, err
	}
	return hr, nil
}

func (r *repositoryImpl) DeleteBloodPressure(ctx context.Context, id int32) error {
	return r.queries.DeleteBloodPressure(ctx, id)
}

func (r *repositoryImpl) DeleteHeartRate(ctx context.Context, id int32) error {
	return r.queries.DeleteHeartRate(ctx, id)
}
