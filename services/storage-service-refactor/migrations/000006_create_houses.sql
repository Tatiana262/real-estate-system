-- +goose Up
-- +goose StatementBegin
INSERT INTO dict_wall_materials(sys_name, title_ru) VALUES 
('slag_concrete', 'Шлакобетон'), 
('expanded_clay_concrete', 'Керамзитбетон'), 
('timber', 'Брус'), 
('wood_brick', 'Дерево, обложено кирпичом'),
('other', 'Другое') ON CONFLICT (sys_name) DO NOTHING;


CREATE TABLE IF NOT EXISTS dict_house_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_house_types(sys_name, title_ru) VALUES 
('house', 'Дом'), 
('cottage', 'Коттедж'), 
('dacha', 'Дача'), 
('townhouse', 'Таунхаус'), 
('part_of_house', 'Часть дома'), 
('agro_manor', 'Агроусадьба'), 
('recreation_center', 'База отдыха'), 
('bathhouse', 'Баня/сауна'), 
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;

CREATE TABLE IF NOT EXISTS dict_roof_materials (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_roof_materials(sys_name, title_ru) VALUES 
('slate', 'Шифер'),
('metal_tile', 'Металлочерепица'),
('metal', 'Металл'),
('soft_roof', 'Мягкая кровля'),
('tile', 'Черепица'),
('wood', 'Доски'),
('waterproofing', 'Гидроизоляция'),
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;

CREATE TABLE IF NOT EXISTS dict_water_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_water_types(sys_name, title_ru) VALUES 
('central', 'Центральное водоснабжение'),
('borehole', 'Скважина'),
('well', 'Колодец'),
('seasonal', 'Сезонная'),
('none', 'Нет'),
('nearby', 'Рядом (по улице)'),
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;

CREATE TABLE IF NOT EXISTS dict_heating_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_heating_types(sys_name, title_ru) VALUES 
('gas', 'Газовое'),
('solid_fuel', 'Твердотопливное'),
('electric', 'Электрическое'),
('central', 'Центральное'),
('none', 'Нет'),
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;

CREATE TABLE IF NOT EXISTS dict_sewage_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_sewage_types(sys_name, title_ru) VALUES 
('central', 'Центральная'),
('local', 'Автономная'),
('cesspool', 'Неканализованный санузел'),
('none', 'Нет'),
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;

CREATE TABLE IF NOT EXISTS dict_gas_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_gas_types(sys_name, title_ru) VALUES 
('in_house', 'В доме'),
('on_street', 'Рядом (по улице)'),
('cylinder', 'Баллонный'),
('none', 'Нет'),
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;

CREATE TABLE IF NOT EXISTS dict_land_rights (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_land_rights(sys_name, title_ru) VALUES 
('private', 'Частная'),
('lifetime_inheritance', 'Пожизненное наследование'),
('rent', 'Аренда'),
('use', 'Пользование'),
('other', 'Другое')
ON CONFLICT (sys_name) DO NOTHING;


CREATE TABLE IF NOT EXISTS houses (
    property_id UUID PRIMARY KEY REFERENCES general_properties(id) ON DELETE CASCADE,
    
    area_total FLOAT,               
    area_living FLOAT,             
    area_kitchen FLOAT,             
    area_plot FLOAT,                
    
    rooms INT,                      
    building_floors INT,            
    year_built INT,                 
    completion_percent INT,         

    has_electricity BOOLEAN, 
    has_hot_water BOOLEAN, 
    
    wall_material_id SMALLINT REFERENCES dict_wall_materials(id), 
    house_type_id SMALLINT REFERENCES dict_house_types(id), 
    roof_material_id SMALLINT REFERENCES dict_roof_materials(id),
    water_type_id SMALLINT REFERENCES dict_water_types(id), 
    heating_type_id SMALLINT REFERENCES dict_heating_types(id), 
    sewage_type_id SMALLINT REFERENCES dict_sewage_types(id), 
    gas_type_id SMALLINT REFERENCES dict_gas_types(id), 
    land_rights_id SMALLINT REFERENCES dict_land_rights(id),

    repair_type_id SMALLINT REFERENCES dict_repair_types(id),
    bathroom_type_id SMALLINT REFERENCES dict_bathroom_types(id) 
);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE houses;
DROP TABLE dict_house_types;
DROP TABLE dict_roof_materials;
DROP TABLE dict_water_types;
DROP TABLE dict_heating_types;
DROP TABLE dict_sewage_types;
DROP TABLE dict_gas_types;
DROP TABLE dict_land_rights;
-- +goose StatementEnd
