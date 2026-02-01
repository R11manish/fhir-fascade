-- name: GetPatient :one
SELECT id, identifier, first_name, last_name, gender, date_of_birth
FROM patients
WHERE id = $1;

-- name: ListPatients :many
SELECT id, identifier, first_name, last_name, gender, date_of_birth
FROM patients
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: SearchPatients :many
SELECT id, identifier, first_name, last_name, gender, date_of_birth
FROM patients
WHERE
  ($1::text = '' OR identifier = $1) AND
  ($2::text = '' OR first_name ILIKE '%' || $2 || '%' OR last_name ILIKE '%' || $2 || '%') AND
  ($3::text = '' OR gender = $3) AND
  ($4::date IS NULL OR date_of_birth = $4)
ORDER BY id
LIMIT $5 OFFSET $6;

-- name: CreatePatient :one
INSERT INTO patients (identifier, first_name, last_name, gender, date_of_birth)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, identifier, first_name, last_name, gender, date_of_birth;

-- name: UpdatePatient :one
UPDATE patients
SET identifier = $2, first_name = $3, last_name = $4, gender = $5, date_of_birth = $6
WHERE id = $1
RETURNING id, identifier, first_name, last_name, gender, date_of_birth;

-- name: DeletePatient :exec
DELETE FROM patients WHERE id = $1;

-- name: CountPatients :one
SELECT COUNT(*) FROM patients;

-- name: CountSearchPatients :one
SELECT COUNT(*)
FROM patients
WHERE
  ($1::text = '' OR identifier = $1) AND
  ($2::text = '' OR first_name ILIKE '%' || $2 || '%' OR last_name ILIKE '%' || $2 || '%') AND
  ($3::text = '' OR gender = $3) AND
  ($4::date IS NULL OR date_of_birth = $4);
