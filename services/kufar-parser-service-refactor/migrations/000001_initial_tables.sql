-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS categories (
    id SMALLSERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS locations (
    id SMALLSERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS fetch_sources (
    id SMALLSERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS search_criteria (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(), 
    category_id SMALLINT NOT NULL REFERENCES categories(id),
    location_id SMALLINT NOT NULL REFERENCES locations(id),
    
    UNIQUE(category_id, location_id) 
);

CREATE TABLE IF NOT EXISTS search_progress (
    criteria_id UUID NOT NULL REFERENCES search_criteria(id) ON DELETE CASCADE,
    source_id SMALLINT NOT NULL REFERENCES fetch_sources(id),
    
    last_ad_time TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT 'epoch',
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    PRIMARY KEY (criteria_id, source_id)
);


INSERT INTO categories (code) VALUES ('apartment'), ('house'), ('commercial'), ('garage_and_parking'), ('plot'), ('room'), ('new_building'), ('hotel') ON CONFLICT (code) DO NOTHING;
INSERT INTO locations (code) VALUES ('Minsk'), ('Minsk_region'), ('Brest_region'), ('Grodno_region'), ('Vitebsk_region'), ('Gomel_region'), ('Mogilev_region') ON CONFLICT (code) DO NOTHING;
INSERT INTO fetch_sources (code) VALUES ('general'), ('booking_room'), ('booking_agro'), ('booking_hotel'), ('booking_house'), ('booking_apartment') ON CONFLICT (code) DO NOTHING;
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE search_progress;
DROP TABLE search_criteria;
DROP TABLE fetch_sources;
DROP TABLE locations;
DROP TABLE categories;
-- +goose StatementEnd