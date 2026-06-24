-- +goose Up
-- +goose StatementBegin

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE task_origin_enum AS ENUM ('SCHEDULED', 'ON_DEMAND', 'MANUALLY_TRIGGERED');
CREATE TYPE status_enum AS ENUM ('PENDING', 'RUNNING', 'COMPLETED', 'FAILED');

CREATE TABLE IF NOT EXISTS tasks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    campaign_id UUID,

    origin task_origin_enum NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,

    status status_enum NOT NULL DEFAULT 'PENDING',

    expected_items INT NOT NULL DEFAULT 0,
    items_new INT NOT NULL DEFAULT 0,
    items_updated INT NOT NULL DEFAULT 0,
    items_pinged INT NOT NULL DEFAULT 0,
    items_errors INT NOT NULL DEFAULT 0,

    target_entity_id UUID,
    user_id UUID NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_on_campaign_id ON tasks (campaign_id);
CREATE INDEX IF NOT EXISTS idx_tasks_watchdog ON tasks (updated_at) WHERE status IN ('RUNNING', 'PENDING');
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tasks;
DROP TYPE IF EXISTS task_origin_enum;
DROP TYPE IF EXISTS status_enum; 
-- +goose StatementEnd