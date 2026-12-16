-- Create "inbox" table
CREATE TABLE "inbox" ("event_id" uuid NOT NULL, "topic" text NOT NULL, "received_at" timestamptz NOT NULL DEFAULT now(), PRIMARY KEY ("event_id"));
