-- +goose Up
-- +goose StatementBegin

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE strategy_enum AS ENUM (
    'SEARCH_NEW', 
    'ACTUALIZE_ONE', 
    'ACTUALIZE_ACTIVE', 
    'ACTUALIZE_ARCHIVED'
);

CREATE TABLE IF NOT EXISTS parsing_campaigns (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    source_code TEXT NOT NULL,
    category_code TEXT NOT NULL,
    location_code TEXT NOT NULL,
    strategy strategy_enum NOT NULL,
    interval_minutes INT NOT NULL,
    batch_size INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_run_at TIMESTAMPTZ,
    created_by UUID NOT NULL,

    UNIQUE(source_code, category_code, location_code, strategy)
);


CREATE INDEX idx_parsing_campaigns_due ON parsing_campaigns (last_run_at) WHERE is_active = true;
CREATE INDEX idx_parsing_campaigns_created_by ON parsing_campaigns (created_by);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS parsing_campaigns;
DROP TYPE IF EXISTS strategy_enum;
-- +goose StatementEnd