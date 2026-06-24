-- +goose Up
-- +goose StatementBegin
CREATE TABLE user_favorites (
    user_id UUID NOT NULL,
    master_object_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, master_object_id) -- Составной первичный ключ, чтобы нельзя было добавить один и тот же объект дважды
);

CREATE INDEX IF NOT EXISTS idx_favorites_on_user_id ON user_favorites (user_id);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_favorites;
-- +goose StatementEnd