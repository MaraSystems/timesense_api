CREATE TABLE "calendars" (
  "id" bigserial PRIMARY KEY,
  "owner_id" bigint NOT NULL,
  "title" varchar NOT NULL,
  "slot_duration" INT NOT NULL, -- minutes
  "start_time" INT NOT NULL,
  "stop_time" INT NOT NULL,
  "days_off" INT[] DEFAULT '{}', -- days off (0=Sun)
  "live_at" timestamptz NOT NULL,
  "expire_at" timestamptz NOT NULL,
  "updated_at" timestamptz DEFAULT (now()),
  "created_at" timestamptz DEFAULT (now())
);

CREATE INDEX ON "calendars" ("owner_id");

ALTER TABLE calendars
ADD CONSTRAINT calendars_owner_id_fkey
FOREIGN KEY (owner_id)
REFERENCES users(id);