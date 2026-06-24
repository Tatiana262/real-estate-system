-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS plots (
    property_id UUID PRIMARY KEY REFERENCES general_properties(id) ON DELETE CASCADE,
    
    area_plot FLOAT NOT NULL, 
    has_electricity BOOLEAN,
    
    water_type_id SMALLINT REFERENCES dict_water_types(id),
    gas_type_id SMALLINT REFERENCES dict_gas_types(id),
    sewage_type_id SMALLINT REFERENCES dict_sewage_types(id),
    land_rights_id SMALLINT REFERENCES dict_land_rights(id)
);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE plots;
-- +goose StatementEnd