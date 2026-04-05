CREATE TABLE "appointments" (
  "id" bigserial PRIMARY KEY,
  "calendar_id" bigint NOT NULL,
  "booker_id" bigint NOT NULL,
  "title" varchar NOT NULL,
  "start_time" INT NOT NULL,
  "stop_time" INT NOT NULL,
  "updated_at" timestamptz DEFAULT (now()),
  "created_at" timestamptz DEFAULT (now())
);

CREATE INDEX ON "appointments" ("calendar_id", "booker_id");

ALTER TABLE "appointments" ADD FOREIGN KEY ("calendar_id") REFERENCES "calendars" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "appointments" ADD FOREIGN KEY ("booker_id") REFERENCES "users" ("id") DEFERRABLE INITIALLY IMMEDIATE;
