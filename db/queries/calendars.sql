-- name: CreateCalendar :one
INSERT INTO calendars (
  owner_id,
  title,
  slot_duration,
  start_time,
  stop_time,
  live_at,
  expire_at,
  week_days
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8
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

-- name: ListCalendarsWithinRange :many
SELECT * FROM calendars
WHERE owner_id = sqlc.arg(owner_id)
AND live_at::date < sqlc.arg(expire_at)
AND expire_at::date > sqlc.arg(live_at)
AND start_time < sqlc.arg(start_time)
AND stop_time > sqlc.arg(stop_time)
ORDER BY live_at
LIMIT sqlc.arg(page_size)
OFFSET sqlc.arg(page_offset);

-- name: UpdateCalendar :one
UPDATE calendars 
SET 
  title = COALESCE(sqlc.arg(title), title),
  slot_duration = COALESCE(sqlc.arg(slot_duration), slot_duration),
  live_at = COALESCE(sqlc.arg(live_at), live_at),
  expire_at = COALESCE(sqlc.arg(expire_at), expire_at),
  start_time = COALESCE(sqlc.arg(start_time), start_time),
  stop_time = COALESCE(sqlc.arg(stop_time), stop_time),
  week_days = COALESCE(sqlc.arg(week_days), week_days),
  updated_at = now()
WHERE id = sqlc.arg(id)
AND owner_id = sqlc.arg(owner_id)
RETURNING *;

-- name: DeleteCalendar :exec
DELETE FROM calendars
WHERE id = $1;