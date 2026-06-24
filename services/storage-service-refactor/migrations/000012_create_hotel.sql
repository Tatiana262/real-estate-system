-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS dict_hotel_types (
    id SMALLSERIAL PRIMARY KEY, 
    sys_name TEXT NOT NULL UNIQUE, 
    title_ru TEXT NOT NULL
);

INSERT INTO dict_hotel_types(sys_name, title_ru) VALUES 
('hotel', 'Отель / Гостиница'),
('hostel', 'Хостел'),
('guest_house', 'Гостевой дом / Усадьба'),
('apart_hotel', 'Апарт-отель'),
('other', 'Другое')
ON CONFLICT (sys_name) DO UPDATE SET title_ru = EXCLUDED.title_ru;

CREATE TABLE IF NOT EXISTS hotels (
    property_id UUID PRIMARY KEY REFERENCES general_properties(id) ON DELETE CASCADE,
    
    -- Время
    check_in_time VARCHAR(10),       
    check_out_time VARCHAR(10),      
    
    -- Вместимость
    rooms_count INT,                 
    max_capacity INT,                
    
    -- Удобства
    has_parking BOOLEAN,
    has_pool BOOLEAN,  
    has_sauna BOOLEAN, 
    
    -- Справочник
    hotel_type_id SMALLINT REFERENCES dict_hotel_types(id)
);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE hotels;
DROP TABLE dict_hotel_types;
-- +goose StatementEnd