-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS dict_commercial_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_commercial_types(sys_name, title_ru) VALUES 
('office', 'Офис'),
('warehouse', 'Склад'),
('production', 'Производство'),
('retail', 'Торговое помещение'),
('catering', 'Общепит'),
('auto_business', 'Автобизнес'),
('beauty_and_health', 'Красота и здоровье'),
('sports_and_fitness', 'Спорт и фитнес'),
('recreation_center', 'Отдых'),
('entertainment', 'Развлечения'),
('open_space', 'Открытая площадка'),
('building', 'Здание'),
('ready_business', 'Бизнес'),
('services_general', 'Сфера услуг'),
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;

CREATE TABLE IF NOT EXISTS commercials (
    property_id UUID PRIMARY KEY REFERENCES general_properties(id) ON DELETE CASCADE,
    
    area_total_min FLOAT,
    area_total_max FLOAT,
  
    floor INT,
    building_floors INT,
    rooms_min INT,        
    rooms_max INT,        
    
    provides_legal_address BOOLEAN,  
    
    has_water BOOLEAN,
    has_heating BOOLEAN,
    has_electricity BOOLEAN,
    has_sewage BOOLEAN,
    
    commercial_type_id SMALLINT REFERENCES dict_commercial_types(id),
    repair_type_id SMALLINT REFERENCES dict_repair_types(id)
);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE commercials;
DROP TABLE dict_commercial_types;
-- +goose StatementEnd
