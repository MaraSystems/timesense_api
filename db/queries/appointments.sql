-- name: CreateAppointment :one
INSERT INTO appointments (
  calendar_id,
  booker_id,
  title,
  start_time,
  stop_time,
  days,
  recurrence,
  months,
  live_at,
  expire_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: GetAppointment :one
SELECT * FROM appointments
WHERE id = $1 
LIMIT 1;

-- name: ListAppointments :many
SELECT * FROM appointments
WHERE calendar_id = $1
ORDER BY id
LIMIT $2
OFFSET $3;

-- name: ListCalendarAppointments :many
SELECT * FROM appointments
WHERE calendar_id = $1
ORDER BY id;

-- name: UpdateAppointment :one
UPDATE appointments 
SET 
  title = COALESCE(sqlc.arg(title), title),
  start_time = COALESCE(sqlc.arg(start_time), start_time),
  stop_time = COALESCE(sqlc.arg(stop_time), stop_time),
  days = COALESCE(sqlc.arg(days), days),
  recurrence = COALESCE(sqlc.arg(recurrence), recurrence),
  months = COALESCE(sqlc.arg(months), months),
  live_at = COALESCE(sqlc.arg(live_at), live_at),
  expire_at = COALESCE(sqlc.arg(expire_at), expire_at),
  updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteAppointment :exec
DELETE FROM appointments
WHERE id = $1;