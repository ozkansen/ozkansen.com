-- +goose Up
ALTER TABLE homepage ADD COLUMN og_image_url text NOT NULL DEFAULT '/static/img/og-default.png';
ALTER TABLE homepage ADD COLUMN google_site_verification text NOT NULL DEFAULT '';
ALTER TABLE homepage ADD COLUMN bing_site_verification text NOT NULL DEFAULT '';
ALTER TABLE homepage ADD COLUMN about_page_md text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE homepage DROP COLUMN about_page_md;
ALTER TABLE homepage DROP COLUMN bing_site_verification;
ALTER TABLE homepage DROP COLUMN google_site_verification;
ALTER TABLE homepage DROP COLUMN og_image_url;
