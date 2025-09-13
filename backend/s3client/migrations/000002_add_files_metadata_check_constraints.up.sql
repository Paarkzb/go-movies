ALTER TABLE files_metadata ADD CONSTRAINT files_metadata_size_check CHECK ( size >= 0 );

ALTER TABLE files_metadata ADD CONSTRAINT files_metadata_rf_movie_id_check CHECK ( rf_movie_id >= 0 );

ALTER TABLE files_metadata ADD CONSTRAINT files_metadata_type_check CHECK  ( type in ('video', 'poster', 'image', 'backdrop', 'trailer'));