-- Create "accounts" table
CREATE TABLE "accounts" ("user_id" text NOT NULL, "display_name" text NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, PRIMARY KEY ("user_id"));
-- Create "outbox" table
CREATE TABLE "outbox" ("id" uuid NOT NULL, "topic" text NOT NULL, "aggregate_id" text NOT NULL, "type" text NOT NULL, "source" text NOT NULL, "occurred_at" timestamptz NOT NULL, "traceparent" text NULL, "payload" bytea NOT NULL, PRIMARY KEY ("id"));
