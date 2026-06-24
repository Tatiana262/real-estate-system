-- +goose Up
-- +goose StatementBegin
CREATE TABLE new_buildings (
    property_id UUID PRIMARY KEY REFERENCES general_properties(id) ON DELETE CASCADE,
    
    developer_name TEXT,         
    
    -- Сроки сдачи
    is_completed BOOLEAN,           
    deadline_quarter INT,            
    deadline_year INT,              
    
    -- Архитектура ЖК
    floors_min INT,                  
    floors_max INT,                  
    
    -- Финансовые условия           
    is_share_participation BOOLEAN,  
    
    wall_material_id SMALLINT REFERENCES dict_wall_materials(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE new_buildings;
-- +goose StatementEnd