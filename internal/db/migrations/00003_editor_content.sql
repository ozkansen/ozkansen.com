-- +goose Up
ALTER TABLE projects ADD COLUMN content_md text NOT NULL DEFAULT '';
ALTER TABLE posts ADD COLUMN content_md text NOT NULL DEFAULT '';
ALTER TABLE posts ADD COLUMN reading_minutes int NOT NULL DEFAULT 1;

-- +goose Down
ALTER TABLE posts DROP COLUMN reading_minutes;
ALTER TABLE posts DROP COLUMN content_md;
ALTER TABLE projects DROP COLUMN content_md;
