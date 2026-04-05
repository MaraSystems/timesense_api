ALTER TABLE IF EXISTS "appointments" DROP CONSTRAINT IF EXISTS "appointments_calendar_id_fkey";

ALTER TABLE IF EXISTS "appointments" DROP CONSTRAINT IF EXISTS "appointments_booker_id_fkey";

DROP TABLE IF EXISTS appointments;