package observation

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/medblocks/fhir-facade/db/generated"
	"github.com/samply/golang-fhir-models/fhir-models/fhir"
)

const (
	LOINCSystem = "http://loinc.org"
	UCUMSystem  = "http://unitsofmeasure.org"

	BloodPressurePanelCode     = "85354-9"
	BloodPressurePanelDisplay  = "Blood pressure panel with all children optional"
	SystolicCode               = "8480-6"
	SystolicDisplay            = "Systolic blood pressure"
	DiastolicCode              = "8462-4"
	DiastolicDisplay           = "Diastolic blood pressure"
	HeartRateCode              = "8867-4"
	HeartRateDisplay           = "Heart rate"

	ObsTypeBloodPressure = "bp"
	ObsTypeHeartRate     = "hr"
)

func ptr[T any](v T) *T {
	return &v
}

func jsonNumber(i int32) *json.Number {
	n := json.Number(strconv.Itoa(int(i)))
	return &n
}

type ObservationType string

func ParseObservationID(id string) (obsType string, numericID int, err error) {
	parts := strings.SplitN(id, "-", 2)
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("invalid observation ID format: %s", id)
	}

	numericID, err = strconv.Atoi(parts[1])
	if err != nil {
		return "", 0, fmt.Errorf("invalid observation ID: %s", id)
	}

	switch parts[0] {
	case ObsTypeBloodPressure, ObsTypeHeartRate:
		return parts[0], numericID, nil
	default:
		return "", 0, fmt.Errorf("unknown observation type: %s", parts[0])
	}
}

func BloodPressureToFHIR(bp db.BloodPressure) fhir.Observation {
	obs := fhir.Observation{
		Id:     ptr(fmt.Sprintf("%s-%d", ObsTypeBloodPressure, bp.ID)),
		Status: fhir.ObservationStatusFinal,
		Code: fhir.CodeableConcept{
			Coding: []fhir.Coding{
				{
					System:  ptr(LOINCSystem),
					Code:    ptr(BloodPressurePanelCode),
					Display: ptr(BloodPressurePanelDisplay),
				},
			},
		},
		Category: []fhir.CodeableConcept{
			{
				Coding: []fhir.Coding{
					{
						System:  ptr("http://terminology.hl7.org/CodeSystem/observation-category"),
						Code:    ptr("vital-signs"),
						Display: ptr("Vital Signs"),
					},
				},
			},
		},
	}

	if bp.PatientID.Valid {
		obs.Subject = &fhir.Reference{
			Reference: ptr(fmt.Sprintf("Patient/%d", bp.PatientID.Int32)),
		}
	}

	if bp.Date.Valid {
		obs.EffectiveDateTime = ptr(bp.Date.Time.Format("2006-01-02"))
	}

	obs.Component = []fhir.ObservationComponent{
		{
			Code: fhir.CodeableConcept{
				Coding: []fhir.Coding{
					{
						System:  ptr(LOINCSystem),
						Code:    ptr(SystolicCode),
						Display: ptr(SystolicDisplay),
					},
				},
			},
			ValueQuantity: &fhir.Quantity{
				Value:  jsonNumber(bp.Systolic),
				Unit:   ptr("mmHg"),
				System: ptr(UCUMSystem),
				Code:   ptr("mm[Hg]"),
			},
		},
		{
			Code: fhir.CodeableConcept{
				Coding: []fhir.Coding{
					{
						System:  ptr(LOINCSystem),
						Code:    ptr(DiastolicCode),
						Display: ptr(DiastolicDisplay),
					},
				},
			},
			ValueQuantity: &fhir.Quantity{
				Value:  jsonNumber(bp.Diastolic),
				Unit:   ptr("mmHg"),
				System: ptr(UCUMSystem),
				Code:   ptr("mm[Hg]"),
			},
		},
	}

	return obs
}

func HeartRateToFHIR(hr db.HeartRate) fhir.Observation {
	obs := fhir.Observation{
		Id:     ptr(fmt.Sprintf("%s-%d", ObsTypeHeartRate, hr.ID)),
		Status: fhir.ObservationStatusFinal,
		Code: fhir.CodeableConcept{
			Coding: []fhir.Coding{
				{
					System:  ptr(LOINCSystem),
					Code:    ptr(HeartRateCode),
					Display: ptr(HeartRateDisplay),
				},
			},
		},
		Category: []fhir.CodeableConcept{
			{
				Coding: []fhir.Coding{
					{
						System:  ptr("http://terminology.hl7.org/CodeSystem/observation-category"),
						Code:    ptr("vital-signs"),
						Display: ptr("Vital Signs"),
					},
				},
			},
		},
	}

	if hr.PatientID.Valid {
		obs.Subject = &fhir.Reference{
			Reference: ptr(fmt.Sprintf("Patient/%d", hr.PatientID.Int32)),
		}
	}

	if hr.Date.Valid {
		obs.EffectiveDateTime = ptr(hr.Date.Time.Format("2006-01-02"))
	}

	obs.ValueQuantity = &fhir.Quantity{
		Value:  jsonNumber(hr.Rate),
		Unit:   ptr("/min"),
		System: ptr(UCUMSystem),
		Code:   ptr("/min"),
	}

	return obs
}

type BloodPressureInput struct {
	PatientID int32
	Systolic  int32
	Diastolic int32
	Date      time.Time
}

type HeartRateInput struct {
	PatientID int32
	Rate      int32
	Date      time.Time
}

func GetObservationType(obs fhir.Observation) (string, error) {
	if len(obs.Code.Coding) == 0 {
		return "", fmt.Errorf("observation must have at least one coding")
	}

	code := obs.Code.Coding[0].Code
	if code == nil {
		return "", fmt.Errorf("observation coding must have a code")
	}

	switch *code {
	case BloodPressurePanelCode:
		return ObsTypeBloodPressure, nil
	case HeartRateCode:
		return ObsTypeHeartRate, nil
	default:
		return "", fmt.Errorf("unsupported observation code: %s", *code)
	}
}

func BloodPressureFromFHIR(obs fhir.Observation) (BloodPressureInput, error) {
	input := BloodPressureInput{}

	if obs.Subject != nil && obs.Subject.Reference != nil {
		ref := *obs.Subject.Reference
		if strings.HasPrefix(ref, "Patient/") {
			idStr := strings.TrimPrefix(ref, "Patient/")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				return input, fmt.Errorf("invalid patient reference: %s", ref)
			}
			input.PatientID = int32(id)
		}
	}

	if obs.EffectiveDateTime != nil {
		t, err := time.Parse("2006-01-02", *obs.EffectiveDateTime)
		if err != nil {
			return input, fmt.Errorf("invalid effectiveDateTime: %s", *obs.EffectiveDateTime)
		}
		input.Date = t
	}

	for _, comp := range obs.Component {
		if len(comp.Code.Coding) == 0 || comp.Code.Coding[0].Code == nil {
			continue
		}

		code := *comp.Code.Coding[0].Code
		if comp.ValueQuantity == nil || comp.ValueQuantity.Value == nil {
			continue
		}

		valueInt, err := comp.ValueQuantity.Value.Int64()
		if err != nil {
			continue
		}
		value := int32(valueInt)

		switch code {
		case SystolicCode:
			input.Systolic = value
		case DiastolicCode:
			input.Diastolic = value
		}
	}

	return input, nil
}

func HeartRateFromFHIR(obs fhir.Observation) (HeartRateInput, error) {
	input := HeartRateInput{}

	if obs.Subject != nil && obs.Subject.Reference != nil {
		ref := *obs.Subject.Reference
		if strings.HasPrefix(ref, "Patient/") {
			idStr := strings.TrimPrefix(ref, "Patient/")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				return input, fmt.Errorf("invalid patient reference: %s", ref)
			}
			input.PatientID = int32(id)
		}
	}

	if obs.EffectiveDateTime != nil {
		t, err := time.Parse("2006-01-02", *obs.EffectiveDateTime)
		if err != nil {
			return input, fmt.Errorf("invalid effectiveDateTime: %s", *obs.EffectiveDateTime)
		}
		input.Date = t
	}

	if obs.ValueQuantity != nil && obs.ValueQuantity.Value != nil {
		valueInt, err := obs.ValueQuantity.Value.Int64()
		if err == nil {
			input.Rate = int32(valueInt)
		}
	}

	return input, nil
}

func ToCreateBloodPressureParams(input BloodPressureInput) db.CreateBloodPressureParams {
	return db.CreateBloodPressureParams{
		PatientID: pgtype.Int4{Int32: input.PatientID, Valid: true},
		Systolic:  input.Systolic,
		Diastolic: input.Diastolic,
		Date:      pgtype.Date{Time: input.Date, Valid: true},
	}
}

func ToCreateHeartRateParams(input HeartRateInput) db.CreateHeartRateParams {
	return db.CreateHeartRateParams{
		PatientID: pgtype.Int4{Int32: input.PatientID, Valid: true},
		Rate:      input.Rate,
		Date:      pgtype.Date{Time: input.Date, Valid: true},
	}
}

func ToUpdateBloodPressureParams(id int32, input BloodPressureInput) db.UpdateBloodPressureParams {
	return db.UpdateBloodPressureParams{
		ID:        id,
		PatientID: pgtype.Int4{Int32: input.PatientID, Valid: true},
		Systolic:  input.Systolic,
		Diastolic: input.Diastolic,
		Date:      pgtype.Date{Time: input.Date, Valid: true},
	}
}

func ToUpdateHeartRateParams(id int32, input HeartRateInput) db.UpdateHeartRateParams {
	return db.UpdateHeartRateParams{
		ID:        id,
		PatientID: pgtype.Int4{Int32: input.PatientID, Valid: true},
		Rate:      input.Rate,
		Date:      pgtype.Date{Time: input.Date, Valid: true},
	}
}
