-- +goose Up
-- +goose StatementBegin
CREATE TABLE apartments (
    id UUID PRIMARY KEY REFERENCES general_properties(id) ON DELETE CASCADE,
    
    rooms INT,                      
    floor INT,
    building_floors INT,            
    year_built INT, 
    area_total FLOAT,
    area_living FLOAT,              
    area_kitchen FLOAT,
    ceiling_height FLOAT,           
    
    is_new_build BOOLEAN DEFAULT FALSE, 
    price_per_square_meter  NUMERIC(14, 2),
    price_total_for_min_days NUMERIC(14, 2),

    repair_type_id INT REFERENCES dict_repair_types(id),
    bathroom_type_id INT REFERENCES dict_bathroom_types(id),
    balcony_type_id INT REFERENCES dict_balcony_types(id),
    wall_material_id INT REFERENCES dict_wall_materials(id)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE apartments;
-- +goose StatementEnd
