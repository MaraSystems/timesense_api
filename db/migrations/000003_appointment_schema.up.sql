CREATE TYPE recurrence_type AS ENUM ('none', 'weekly', 'monthly');

CREATE TABLE "appointments" (
  "id" bigserial PRIMARY KEY,
  "calendar_id" bigint NOT NULL,
  "booker_id" bigint NOT NULL,
  "title" varchar NOT NULL,
  "start_time" INT NOT NULL,
  "stop_time" INT NOT NULL,
  "days" INT[] NOT NULL,
  "recurrence" recurrence_type NOT NULL DEFAULT 'none',
  "months" INT[] DEFAULT '{}',
  "live_at" timestamptz NOT NULL,
  "expire_at" timestamptz NOT NULL,
  "updated_at" timestamptz DEFAULT (now()),
  "created_at" timestamptz DEFAULT (now()),
  "rebook" BOOLEAN DEFAULT FALSE
);

CREATE INDEX ON "appointments" ("calendar_id", "booker_id");

ALTER TABLE "appointments" ADD FOREIGN KEY ("calendar_id") REFERENCES "calendars" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "appointments" ADD FOREIGN KEY ("booker_id") REFERENCES "users" ("id") DEFERRABLE INITIALLY IMMEDIATE;
