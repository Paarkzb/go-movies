CREATE TABLE IF NOT EXISTS files_metadata (
    id bigserial PRIMARY KEY,
    created_at timestamp(0) with time zone NOT NULL DEFAULT NOW(),
    rf_movie_id bigserial NOT NULL,
    type text NOT NULL,
    url text NOT NULL,
    original_name text NOT NULL,
    size integer NOT NULL,
    mime_type text NOT NULL,
    error text NULL DEFAULT NULL
);

CREATE TABLE IF NOT EXISTS video_info (
    id bigserial PRIMARY KEY,
    rf_file_metadata_id bigint NOT NULL REFERENCES files_metadata ON DELETE CASCADE,
    resolution text NULL DEFAULT NULL,
    duration interval NULL DEFAULT NULL
);