ALTER TABLE files_metadata DROP CONSTRAINT IF EXISTS files_metadata_size_check;

ALTER TABLE files_metadata DROP CONSTRAINT IF EXISTS files_metadata_rf_movie_id_check;

ALTER TABLE files_metadata DROP CONSTRAINT IF EXISTS files_metadata_type_check;