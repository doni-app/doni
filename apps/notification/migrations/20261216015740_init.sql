-- Create "inbox" table
CREATE TABLE "inbox" ("event_id" uuid NOT NULL, "topic" text NOT NULL, "received_at" timestamptz NOT NULL DEFAULT now(), PRIMARY KEY ("event_id"));
-- Create "notifications" table
CREATE TABLE "notifications" ("id" uuid NOT NULL, "user_id" text NOT NULL, "kind" text NOT NULL, "status" text NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "notifications_kind_check" CHECK (kind = 'welcome'::text), CONSTRAINT "notifications_status_check" CHECK (status = ANY (ARRAY['pending'::text, 'sent'::text, 'failed'::text])));
-- Create index "notifications_by_user" to table: "notifications"
CREATE INDEX "notifications_by_user" ON "notifications" ("user_id", "id" DESC);
-- Create index "notifications_one_welcome_per_user" to table: "notifications"
CREATE UNIQUE INDEX "notifications_one_welcome_per_user" ON "notifications" ("user_id") WHERE (kind = 'welcome'::text);
