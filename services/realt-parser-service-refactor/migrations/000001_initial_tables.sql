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


INSERT INTO categories (code) VALUES ('apartment'), ('house'), ('commercial'), ('garage_and_parking'), ('plot'), ('room'), ('new_building'), ('hotel');
INSERT INTO locations (code) VALUES ('Minsk'), ('Minsk_region'), ('Brest_region'), ('Grodno_region'), ('Vitebsk_region'), ('Gomel_region'), ('Mogilev_region');
INSERT INTO fetch_sources (code) VALUES 
('apt_sale'), ('apt_rent'), ('apt_booking'),
('house_sale'), ('dacha_sale'), ('house_rent'), ('house_booking'), ('agro_booking'), ('recreation_booking'),
('garage_sale'), ('garage_rent'),
('comm_office_sale'), ('comm_office_rent'), ('comm_warehouse_sale'), ('comm_warehouse_rent'), ('comm_shop_sale'), ('comm_shop_rent'), 
('comm_restaurant_sale'), ('comm_restaurant_rent'), ('comm_service_sale'), ('comm_service_rent'), ('comm_business_sale'), ('comm_business_rent'),
('comm_building_sale'), ('comm_building_rent'), ('comm_production_sale'), ('comm_production_rent'),
('room_sale'), ('room_rent'), ('room_booking'),
('plot_sale'),
('new_building_sale'),
('hotel_rent'), ('hotel_booking');
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE search_progress;
DROP TABLE search_criteria;
DROP TABLE fetch_sources;
DROP TABLE locations;
DROP TABLE categories;
-- +goose StatementEnd