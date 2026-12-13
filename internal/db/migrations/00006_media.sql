-- +goose Up
CREATE TABLE media (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    stored_name text UNIQUE NOT NULL,
    original_name text NOT NULL,
    mime text NOT NULL,
    size_bytes bigint NOT NULL,
    width int NOT NULL DEFAULT 0,
    height int NOT NULL DEFAULT 0,
    alt_text text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    uploaded_by uuid REFERENCES users (id) ON DELETE SET NULL
);

CREATE INDEX media_created_idx ON media (created_at DESC);

-- +goose Down
DROP TABLE media;
