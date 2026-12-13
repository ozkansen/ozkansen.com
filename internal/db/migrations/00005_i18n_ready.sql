-- +goose Up
ALTER TABLE homepage DROP CONSTRAINT IF EXISTS homepage_id_check;
ALTER TABLE homepage ADD COLUMN locale text NOT NULL DEFAULT 'tr';
ALTER TABLE homepage ADD CONSTRAINT homepage_locale_key UNIQUE (locale);

ALTER TABLE posts ADD COLUMN locale text NOT NULL DEFAULT 'tr';
ALTER TABLE posts ADD COLUMN translation_key uuid NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE posts DROP CONSTRAINT IF EXISTS posts_slug_key;
ALTER TABLE posts ADD CONSTRAINT posts_locale_slug_key UNIQUE (locale, slug);
CREATE INDEX posts_locale_home_idx ON posts (locale, status, published_at DESC);

ALTER TABLE projects ADD COLUMN locale text NOT NULL DEFAULT 'tr';
ALTER TABLE projects ADD COLUMN translation_key uuid NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_slug_key;
ALTER TABLE projects ADD CONSTRAINT projects_locale_slug_key UNIQUE (locale, slug);
CREATE INDEX projects_locale_home_idx ON projects (locale, published, featured DESC, sort_order, year DESC);

-- +goose Down
DROP INDEX IF EXISTS projects_locale_home_idx;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_locale_slug_key;
ALTER TABLE projects ADD CONSTRAINT projects_slug_key UNIQUE (slug);
ALTER TABLE projects DROP COLUMN translation_key;
ALTER TABLE projects DROP COLUMN locale;

DROP INDEX IF EXISTS posts_locale_home_idx;
ALTER TABLE posts DROP CONSTRAINT IF EXISTS posts_locale_slug_key;
ALTER TABLE posts ADD CONSTRAINT posts_slug_key UNIQUE (slug);
ALTER TABLE posts DROP COLUMN translation_key;
ALTER TABLE posts DROP COLUMN locale;

ALTER TABLE homepage DROP CONSTRAINT IF EXISTS homepage_locale_key;
DELETE FROM homepage WHERE locale <> 'tr';
ALTER TABLE homepage DROP COLUMN locale;
ALTER TABLE homepage ADD CONSTRAINT homepage_id_check CHECK (id = 1);
