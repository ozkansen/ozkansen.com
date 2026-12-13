-- +goose Up
CREATE TABLE redirects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    from_path text UNIQUE NOT NULL,
    to_path text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX redirects_from_idx ON redirects (from_path);

-- +goose Down
DROP TABLE redirects;
