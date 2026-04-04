CREATE TABLE "appointments" (
  "id" bigserial PRIMARY KEY,
  "owner_id" bigint,
  "booker_id" bigint,
  "title" varchar NOT NULL,
  "start_at" timestamptz NOT NULL,
  "stop_at" timestamptz NOT NULL,
  "updated_at" timestamptz DEFAULT (now()),
  "created_at" timestamptz DEFAULT (now())
);

CREATE INDEX ON "appointments" ("owner_id", "booker_id");

ALTER TABLE "appointments" ADD FOREIGN KEY ("owner_id") REFERENCES "users" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "appointments" ADD FOREIGN KEY ("booker_id") REFERENCES "users" ("id") DEFERRABLE INITIALLY IMMEDIATE;
