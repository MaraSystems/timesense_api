-- name: CreateAppointment :one
INSERT INTO appointments (
  owner_id,
  booker_id,
  title,
  start_at,
  stop_at
) VALUES (
  $1, $2, $3, $4, $5
)
RETURNING *;

-- name: GetAppointment :one
SELECT * FROM appointments
WHERE id = $1 
LIMIT 1;

-- name: GetAppointmentForUpdate :one
SELECT * FROM appointments
WHERE id = $1 
LIMIT 1
FOR NO KEY UPDATE;

-- name: ListAppointments :many
SELECT * FROM appointments
WHERE owner_id = $1
ORDER BY id
LIMIT $2
OFFSET $3;

-- name: UpdateAppointment :one
UPDATE appointments 
SET 
  title = COALESCE(sqlc.arg(title), title),
  start_at = COALESCE(sqlc.arg(start_at), start_at),
  stop_at = COALESCE(sqlc.arg(stop_at), stop_at),
  updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteAppointment :exec
DELETE FROM appointments
WHERE id = $1;