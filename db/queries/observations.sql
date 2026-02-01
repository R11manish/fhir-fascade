-- Blood Pressure queries

-- name: GetBloodPressure :one
SELECT id, patient_id, systolic, diastolic, date
FROM blood_pressure
WHERE id = $1;

-- name: ListBloodPressures :many
SELECT id, patient_id, systolic, diastolic, date
FROM blood_pressure
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: SearchBloodPressures :many
SELECT id, patient_id, systolic, diastolic, date
FROM blood_pressure
WHERE
  ($1::int = 0 OR patient_id = $1) AND
  ($2::date IS NULL OR date = $2)
ORDER BY id
LIMIT $3 OFFSET $4;

-- name: CreateBloodPressure :one
INSERT INTO blood_pressure (patient_id, systolic, diastolic, date)
VALUES ($1, $2, $3, $4)
RETURNING id, patient_id, systolic, diastolic, date;

-- name: UpdateBloodPressure :one
UPDATE blood_pressure
SET patient_id = $2, systolic = $3, diastolic = $4, date = $5
WHERE id = $1
RETURNING id, patient_id, systolic, diastolic, date;

-- name: DeleteBloodPressure :exec
DELETE FROM blood_pressure WHERE id = $1;

-- name: CountBloodPressures :one
SELECT COUNT(*) FROM blood_pressure;

-- name: CountSearchBloodPressures :one
SELECT COUNT(*)
FROM blood_pressure
WHERE
  ($1::int = 0 OR patient_id = $1) AND
  ($2::date IS NULL OR date = $2);

-- Heart Rate queries

-- name: GetHeartRate :one
SELECT id, patient_id, rate, date
FROM heart_rate
WHERE id = $1;

-- name: ListHeartRates :many
SELECT id, patient_id, rate, date
FROM heart_rate
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: SearchHeartRates :many
SELECT id, patient_id, rate, date
FROM heart_rate
WHERE
  ($1::int = 0 OR patient_id = $1) AND
  ($2::date IS NULL OR date = $2)
ORDER BY id
LIMIT $3 OFFSET $4;

-- name: CreateHeartRate :one
INSERT INTO heart_rate (patient_id, rate, date)
VALUES ($1, $2, $3)
RETURNING id, patient_id, rate, date;

-- name: UpdateHeartRate :one
UPDATE heart_rate
SET patient_id = $2, rate = $3, date = $4
WHERE id = $1
RETURNING id, patient_id, rate, date;

-- name: DeleteHeartRate :exec
DELETE FROM heart_rate WHERE id = $1;

-- name: CountHeartRates :one
SELECT COUNT(*) FROM heart_rate;

-- name: CountSearchHeartRates :one
SELECT COUNT(*)
FROM heart_rate
WHERE
  ($1::int = 0 OR patient_id = $1) AND
  ($2::date IS NULL OR date = $2);
