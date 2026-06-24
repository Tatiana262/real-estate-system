-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS dict_garage_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_garage_types(sys_name, title_ru) VALUES 
('garage', 'Гараж'),
('parking_place', 'Машиноместо'),
('box', 'Бокс'),
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;


CREATE TABLE IF NOT EXISTS dict_parking_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_parking_types(sys_name, title_ru) VALUES 
('surface', 'Наземная'),
('underground', 'Подземная'),
('multilevel', 'Многоуровневая'),
('roof', 'На крыше'),
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;

CREATE TABLE IF NOT EXISTS garages_and_parkings (
    property_id UUID PRIMARY KEY REFERENCES general_properties(id) ON DELETE CASCADE,
    
    -- Площади (Диапазоны)
    area_total_min FLOAT,
    area_total_max FLOAT,
    
    -- Характеристики (Флаги)
    has_electricity BOOLEAN,
    has_water BOOLEAN,
    
    -- Справочники
    garage_type_id SMALLINT REFERENCES dict_garage_types(id),
    parking_type_id SMALLINT REFERENCES dict_parking_types(id),
    wall_material_id SMALLINT REFERENCES dict_wall_materials(id),
    heating_type_id SMALLINT REFERENCES dict_heating_types(id)
);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE garages_and_parkings;
DROP TABLE dict_garage_types;
DROP TABLE dict_parking_types;
-- +goose StatementEnd
