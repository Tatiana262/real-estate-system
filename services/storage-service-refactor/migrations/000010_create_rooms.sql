-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS rooms (
    property_id UUID PRIMARY KEY REFERENCES general_properties(id) ON DELETE CASCADE,
    
    area_flat FLOAT,              
    area_kitchen FLOAT,           
    rooms_total INT,             
    
    area_room FLOAT,             
    rooms_offered INT,             
    flat_share FLOAT,              
    
    floor INT,
    building_floors INT,
    year_built INT,
   
    is_new_build BOOLEAN DEFAULT FALSE,
    has_furniture BOOLEAN DEFAULT FALSE,
    
    repair_type_id SMALLINT REFERENCES dict_repair_types(id),
    bathroom_type_id SMALLINT REFERENCES dict_bathroom_types(id),
    balcony_type_id SMALLINT REFERENCES dict_balcony_types(id),
    wall_material_id SMALLINT REFERENCES dict_wall_materials(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE rooms;
-- +goose StatementEnd