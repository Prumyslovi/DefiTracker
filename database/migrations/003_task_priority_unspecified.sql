-- Adds an explicit 'undefined' priority to existing installations.
-- Run once against an existing PostgreSQL volume before deploying the matching backend.
ALTER TYPE task_priority ADD VALUE IF NOT EXISTS 'undefined';
