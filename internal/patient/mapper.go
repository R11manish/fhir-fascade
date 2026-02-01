package patient

import (
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/medblocks/fhir-facade/db/generated"
	"github.com/samply/golang-fhir-models/fhir-models/fhir"
)

func ptr[T any](v T) *T {
	return &v
}

func ToFHIR(p db.Patient) fhir.Patient {
	patient := fhir.Patient{
		Id: ptr(strconv.Itoa(int(p.ID))),
	}

	if p.Identifier.Valid {
		patient.Identifier = []fhir.Identifier{
			{
				System: ptr("http://hospital.example.org/patients"),
				Value:  ptr(p.Identifier.String),
			},
		}
	}

	patient.Name = []fhir.HumanName{
		{
			Family: ptr(p.LastName),
			Given:  []string{p.FirstName},
		},
	}

	if p.Gender.Valid {
		switch p.Gender.String {
		case "male":
			patient.Gender = ptr(fhir.AdministrativeGenderMale)
		case "female":
			patient.Gender = ptr(fhir.AdministrativeGenderFemale)
		case "other":
			patient.Gender = ptr(fhir.AdministrativeGenderOther)
		case "unknown":
			patient.Gender = ptr(fhir.AdministrativeGenderUnknown)
		}
	}

	if p.DateOfBirth.Valid {
		patient.BirthDate = ptr(p.DateOfBirth.Time.Format("2006-01-02"))
	}

	return patient
}

type CreatePatientInput struct {
	Identifier  *string
	FirstName   string
	LastName    string
	Gender      *string
	DateOfBirth *time.Time
}

func FromFHIR(p fhir.Patient) CreatePatientInput {
	input := CreatePatientInput{}

	if len(p.Identifier) > 0 && p.Identifier[0].Value != nil {
		input.Identifier = p.Identifier[0].Value
	}

	if len(p.Name) > 0 {
		if p.Name[0].Family != nil {
			input.LastName = *p.Name[0].Family
		}
		if len(p.Name[0].Given) > 0 {
			input.FirstName = p.Name[0].Given[0]
		}
	}

	if p.Gender != nil {
		genderStr := string(*p.Gender)
		input.Gender = &genderStr
	}

	if p.BirthDate != nil {
		if t, err := time.Parse("2006-01-02", *p.BirthDate); err == nil {
			input.DateOfBirth = &t
		}
	}

	return input
}

func ToCreateParams(input CreatePatientInput) db.CreatePatientParams {
	params := db.CreatePatientParams{
		FirstName: input.FirstName,
		LastName:  input.LastName,
	}

	if input.Identifier != nil {
		params.Identifier = pgtype.Text{String: *input.Identifier, Valid: true}
	}

	if input.Gender != nil {
		params.Gender = pgtype.Text{String: *input.Gender, Valid: true}
	}

	if input.DateOfBirth != nil {
		params.DateOfBirth = pgtype.Date{Time: *input.DateOfBirth, Valid: true}
	}

	return params
}

func ToUpdateParams(id int32, input CreatePatientInput) db.UpdatePatientParams {
	params := db.UpdatePatientParams{
		ID:        id,
		FirstName: input.FirstName,
		LastName:  input.LastName,
	}

	if input.Identifier != nil {
		params.Identifier = pgtype.Text{String: *input.Identifier, Valid: true}
	}

	if input.Gender != nil {
		params.Gender = pgtype.Text{String: *input.Gender, Valid: true}
	}

	if input.DateOfBirth != nil {
		params.DateOfBirth = pgtype.Date{Time: *input.DateOfBirth, Valid: true}
	}

	return params
}
