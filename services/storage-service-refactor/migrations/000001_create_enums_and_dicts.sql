-- +goose Up
-- +goose StatementBegin


CREATE TYPE deal_type_enum AS ENUM ('sale', 'rent', 'daily_rent');
CREATE TYPE status_enum AS ENUM ('active', 'archived');
CREATE TYPE category_enum AS ENUM ('apartment', 'house', 'room', 'plot', 'garage_and_parking', 'commercial', 'hotel', 'new_building');
CREATE TYPE region_enum AS ENUM ('Minsk', 'Minsk_region', 'Brest_region', 'Grodno_region', 'Vitebsk_region', 'Gomel_region', 'Mogilev_region');
CREATE TYPE source_enum AS ENUM ('kufar', 'realt');
CREATE TYPE price_type_enum AS ENUM ('total', 'per_m2', 'per_person');

CREATE TABLE dict_categories (
    id SMALLSERIAL PRIMARY KEY,
    sys_name category_enum NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS dict_regions (
    id SMALLSERIAL PRIMARY KEY,
    sys_name region_enum NOT NULL UNIQUE, -- "minsk", "brest_region" и т.д.
    title_ru TEXT NOT NULL
);

INSERT INTO dict_categories (sys_name, title_ru) VALUES 
('apartment', 'Квартиры'), 
('house', 'Дома, коттеджи, загородная'), 
('commercial', 'Коммерческая'),
('room', 'Комнаты'), 
('plot', 'Участки'), 
('garage_and_parking', 'Гаражи и стоянки'), 
('hotel', 'Отели, гостиницы'), 
('new_building', 'Новостройки') ON CONFLICT (sys_name) DO NOTHING;

INSERT INTO dict_regions (sys_name, title_ru) VALUES 
('Minsk', 'Минск'), 
('Minsk_region', 'Минская область'), 
('Brest_region', 'Брестская область'), 
('Grodno_region', 'Гродненская область'), 
('Vitebsk_region', 'Витебская область'), 
('Gomel_region', 'Гомельская область'), 
('Mogilev_region', 'Могилёвская область') ON CONFLICT (sys_name) DO NOTHING;


CREATE TABLE dict_repair_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);
CREATE TABLE dict_bathroom_types (
    id SMALLSERIAL PRIMARY KEY,
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);
CREATE TABLE dict_balcony_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);
CREATE TABLE dict_wall_materials (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_repair_types(sys_name, title_ru) VALUES 
('euro', 'Евроремонт'), 
('design', 'Дизайнерский'), 
('cosmetic', 'Косметический'), 
('construction', 'Строительная отделка'), 
('none', 'Без ремонта'), 
('needs_repair', 'Требуется ремонт'),
('other', 'Другое') ON CONFLICT (sys_name) DO NOTHING;

INSERT INTO dict_bathroom_types(sys_name, title_ru) VALUES 
('multiple', '2 и более'), 
('separated', 'Раздельный'), 
('combined', 'Совмещённый'),
('other', 'Другое') ON CONFLICT (sys_name) DO NOTHING;

INSERT INTO dict_balcony_types(sys_name, title_ru) VALUES 
('balcony', 'Есть'), 
('none', 'Нет'), 
('loggia', 'Лоджия'), 
('terrace', 'Терраса'), 
('multiple', '2 и более'),
('other', 'Другое') ON CONFLICT (sys_name) DO NOTHING;

INSERT INTO dict_wall_materials(sys_name, title_ru) VALUES 
('panel', 'Панельный'), 
('brick', 'Кирпичный'), 
('monolith', 'Монолитный'), 
('frame_block', 'Каркасно-блочный'), 
('block', 'Блочный'), 
('frame', 'Каркасный'), 
('wood', 'Бревенчатый'),
('other', 'Другое') ON CONFLICT (sys_name) DO NOTHING;
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE dict_categories;
DROP TABLE dict_regions;
DROP TABLE dict_repair_types;
DROP TABLE dict_bathroom_types;
DROP TABLE dict_balcony_types;
DROP TABLE dict_wall_materials;

DROP TYPE deal_type_enum;
DROP TYPE status_enum;
DROP TYPE category_enum;
DROP TYPE source_enum;
DROP TYPE region_enum;
DROP TYPE price_type_enum;
-- +goose StatementEnd