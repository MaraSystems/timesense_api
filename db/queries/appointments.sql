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
WHERE calendar_id = COALESCE(sqlc.narg(calendar_id)::bigint, calendar_id)
AND booker_id = COALESCE(sqlc.narg(booker_id)::bigint, booker_id)
AND live_at <= COALESCE(sqlc.narg(live_at)::timestamptz, expire_at) 
AND expire_at >= COALESCE(sqlc.narg(expire_at)::timestamptz, live_at)
ORDER BY id
LIMIT sqlc.arg(page_size)
OFFSET sqlc.arg(page_offset);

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
  updated_at = now(),
  rebook = FALSE
WHERE id = sqlc.arg(id)
RETURNING *;


-- name: InvalidateAppointment :one
UPDATE appointments 
SET 
  rebook = COALESCE(sqlc.arg(rebook), rebook),
  updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteAppointment :exec
DELETE FROM appointments
WHERE id = $1;