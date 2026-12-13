-- +goose Up
CREATE TABLE homepage (
    id smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    name text NOT NULL DEFAULT 'Özkan Şen',
    seo_title text NOT NULL DEFAULT '',
    seo_description text NOT NULL DEFAULT '',
    folio_left text NOT NULL DEFAULT '',
    folio_right text NOT NULL DEFAULT '',
    continuation_folio_left text NOT NULL DEFAULT '',
    continuation_folio_right text NOT NULL DEFAULT '',
    hero_lines jsonb NOT NULL DEFAULT '[]'::jsonb,
    standfirst text NOT NULL DEFAULT '',
    about text NOT NULL DEFAULT '',
    about_link_label text NOT NULL DEFAULT 'Dosyayı aç',
    status_label text NOT NULL DEFAULT 'Şu an',
    status_main text NOT NULL DEFAULT '',
    status_meta text NOT NULL DEFAULT '',
    experience jsonb NOT NULL DEFAULT '[]'::jsonb,
    experience_note text NOT NULL DEFAULT '',
    experience_count text NOT NULL DEFAULT '',
    contact_note text NOT NULL DEFAULT '',
    email text NOT NULL DEFAULT '',
    socials jsonb NOT NULL DEFAULT '[]'::jsonb,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE projects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text UNIQUE NOT NULL,
    title text NOT NULL,
    summary text NOT NULL DEFAULT '',
    sector text NOT NULL DEFAULT '',
    role text NOT NULL DEFAULT '',
    year int,
    stack text[] NOT NULL DEFAULT '{}',
    sort_order int NOT NULL DEFAULT 0,
    featured boolean NOT NULL DEFAULT false,
    published boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX projects_home_idx ON projects (published, featured DESC, sort_order, year DESC);

CREATE TABLE posts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text UNIQUE NOT NULL,
    title text NOT NULL,
    excerpt text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    published_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX posts_home_idx ON posts (status, published_at DESC);

-- +goose Down
DROP TABLE posts;
DROP TABLE projects;
DROP TABLE homepage;
