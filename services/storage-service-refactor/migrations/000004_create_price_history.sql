-- +goose Up
-- +goose StatementBegin
CREATE TABLE price_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    master_object_id UUID NOT NULL REFERENCES master_objects(id) ON DELETE CASCADE,
    
    price_usd NUMERIC (14, 2) NOT NULL,
    price_byn NUMERIC (14, 2) NOT NULL,

    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_price_history_master_id ON price_history(master_object_id);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE price_history;
-- +goose StatementEnd