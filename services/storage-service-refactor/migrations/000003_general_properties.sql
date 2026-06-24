-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE general_properties (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    master_object_id UUID NOT NULL REFERENCES master_objects(id) ON DELETE CASCADE,
    is_best_in_cluster BOOLEAN DEFAULT TRUE,
    source source_enum NOT NULL,
    source_ad_id TEXT NOT NULL,
    ad_link TEXT NOT NULL,
    status status_enum DEFAULT 'active',
    category_id SMALLINT NOT NULL REFERENCES dict_categories(id),
    deal_type deal_type_enum NOT NULL,
    price_usd NUMERIC(14, 2) NOT NULL,
    price_byn NUMERIC(14, 2) NOT NULL,
    currency VARCHAR(3) CHECK (currency IN ('USD', 'BYN', 'EUR')),
    price_type price_type_enum NOT NULL DEFAULT 'total',
    coordinates GEOGRAPHY(Point, 4326) NOT NULL,
    region_id SMALLINT NOT NULL REFERENCES dict_regions(id),        
    osm_district TEXT,      
    osm_locality TEXT,      
    osm_subdistrict TEXT,   
    osm_microdistrict TEXT, 
    listed_at TIMESTAMPTZ NOT NULL,
    parsed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    archived_at TIMESTAMPTZ,  
    seller_type TEXT NOT NULL CHECK (seller_type IN ('owner', 'agency', 'unknown')),
    seller_name TEXT,              
    raw_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    embedding vector(768),
    search_vector tsvector GENERATED ALWAYS AS (to_tsvector('russian', raw_payload::text)) STORED,
    UNIQUE(source, source_ad_id)
);

CREATE INDEX idx_general_search ON general_properties USING GIN(search_vector);
CREATE INDEX idx_general_embedding ON general_properties USING hnsw (embedding vector_cosine_ops);

CREATE INDEX idx_general_master_id ON general_properties(master_object_id);
CREATE INDEX idx_general_feed_default ON general_properties(status, is_best_in_cluster, parsed_at DESC NULLS LAST);

CREATE INDEX idx_general_category_region ON general_properties(category_id, region_id);
CREATE INDEX idx_general_locality ON general_properties(osm_locality);
CREATE INDEX idx_general_district ON general_properties(osm_district);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE general_properties;
-- +goose StatementEnd