-- Photos from other people need their author, licence and source shown.
ALTER TABLE venue_photos
    ADD COLUMN credit     text NOT NULL DEFAULT '',
    ADD COLUMN source_url text NOT NULL DEFAULT '';
