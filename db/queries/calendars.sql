-- name: CreateCalendar :one
INSERT INTO calendars (
  owner_id,
  title,
  slot_duration,
  life_span,
  start_time,
  stop_time,
  days_off
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;

-- name: GetCalendar :one
SELECT * FROM calendars
WHERE id = $1 
LIMIT 1;

-- name: ListCalendars :many
SELECT * FROM calendars
WHERE owner_id = $1
ORDER BY id
LIMIT $2
OFFSET $3;

-- name: UpdateCalendar :one
UPDATE calendars 
SET 
  title = COALESCE(sqlc.arg(title), title),
  slot_duration = COALESCE(sqlc.arg(slot_duration), slot_duration),
  life_span = COALESCE(sqlc.arg(life_span), life_span),
  start_time = COALESCE(sqlc.arg(start_time), start_time),
  stop_time = COALESCE(sqlc.arg(stop_time), stop_time),
  days_off = COALESCE(sqlc.arg(days_off), days_off),
  updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteCalendar :exec
DELETE FROM calendars
WHERE id = $1;