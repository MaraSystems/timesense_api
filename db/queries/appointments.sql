-- name: CreateAppointment :one
INSERT INTO appointments (
  calendar_id,
  booker_id,
  title,
  start_time,
  stop_time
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
WHERE calendar_id = $1
ORDER BY id
LIMIT $2
OFFSET $3;

-- name: UpdateAppointment :one
UPDATE appointments 
SET 
  title = COALESCE(sqlc.arg(title), title),
  start_time = COALESCE(sqlc.arg(start_time), start_time),
  stop_time = COALESCE(sqlc.arg(stop_time), stop_time),
  updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteAppointment :exec
DELETE FROM appointments
WHERE id = $1;