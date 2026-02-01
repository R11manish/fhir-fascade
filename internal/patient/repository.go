package patient

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/medblocks/fhir-facade/db/generated"
)

var ErrNotFound = errors.New("patient not found")

type Repository interface {
	Get(ctx context.Context, id int32) (db.Patient, error)
	Search(ctx context.Context, params SearchParams) ([]db.Patient, int64, error)
	Create(ctx context.Context, params db.CreatePatientParams) (db.Patient, error)
	Update(ctx context.Context, params db.UpdatePatientParams) (db.Patient, error)
	Delete(ctx context.Context, id int32) error
}

type SearchParams struct {
	Identifier *string
	Name       *string
	Gender     *string
	BirthDate  *time.Time
	Limit      int32
	Offset     int32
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

func (r *repositoryImpl) Get(ctx context.Context, id int32) (db.Patient, error) {
	patient, err := r.queries.GetPatient(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Patient{}, ErrNotFound
		}
		return db.Patient{}, err
	}
	return patient, nil
}

func (r *repositoryImpl) Search(ctx context.Context, params SearchParams) ([]db.Patient, int64, error) {
	searchParams := db.SearchPatientsParams{
		Limit:  params.Limit,
		Offset: params.Offset,
	}

	countParams := db.CountSearchPatientsParams{}

	if params.Identifier != nil {
		searchParams.Column1 = *params.Identifier
		countParams.Column1 = *params.Identifier
	}

	if params.Name != nil {
		searchParams.Column2 = *params.Name
		countParams.Column2 = *params.Name
	}

	if params.Gender != nil {
		searchParams.Column3 = *params.Gender
		countParams.Column3 = *params.Gender
	}

	if params.BirthDate != nil {
		searchParams.Column4 = pgtype.Date{Time: *params.BirthDate, Valid: true}
		countParams.Column4 = pgtype.Date{Time: *params.BirthDate, Valid: true}
	}

	patients, err := r.queries.SearchPatients(ctx, searchParams)
	if err != nil {
		return nil, 0, err
	}

	count, err := r.queries.CountSearchPatients(ctx, countParams)
	if err != nil {
		return nil, 0, err
	}

	return patients, count, nil
}

func (r *repositoryImpl) Create(ctx context.Context, params db.CreatePatientParams) (db.Patient, error) {
	return r.queries.CreatePatient(ctx, params)
}

func (r *repositoryImpl) Update(ctx context.Context, params db.UpdatePatientParams) (db.Patient, error) {
	patient, err := r.queries.UpdatePatient(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Patient{}, ErrNotFound
		}
		return db.Patient{}, err
	}
	return patient, nil
}

func (r *repositoryImpl) Delete(ctx context.Context, id int32) error {
	err := r.queries.DeletePatient(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
