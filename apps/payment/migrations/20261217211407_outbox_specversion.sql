-- Modify "outbox" table
ALTER TABLE "outbox" ADD COLUMN "specversion" text NOT NULL DEFAULT '1.0';
