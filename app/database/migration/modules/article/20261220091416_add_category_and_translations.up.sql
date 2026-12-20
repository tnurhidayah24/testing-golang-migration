-- TODO: write forward SQL.
CREATE TABLE "article".category (
    id serial PRIMARY KEY,
    slug varchar(100) NOT NULL UNIQUE,
    name varchar(100) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE "article".mod_article
    ADD COLUMN category_id integer REFERENCES "article".category(id) ON DELETE SET NULL,
    ADD COLUMN status varchar(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    ADD COLUMN published_at timestamptz,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();

CREATE INDEX idx_mod_article_category_id ON "article".mod_article (category_id);
CREATE INDEX idx_mod_article_status_published_at ON "article".mod_article (status, published_at DESC);

CREATE TABLE "article".article_translation (
    id serial PRIMARY KEY,
    article_id integer NOT NULL REFERENCES "article".mod_article(id) ON DELETE CASCADE,
    locale varchar(10) NOT NULL CHECK (locale IN ('id', 'en')),
    slug varchar(180) NOT NULL,
    title varchar(200) NOT NULL,
    excerpt text NOT NULL DEFAULT '',
    content text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_article_translation_article_locale UNIQUE (article_id, locale),
    CONSTRAINT uq_article_translation_locale_slug UNIQUE (locale, slug)
);

CREATE INDEX idx_article_translation_article_id ON "article".article_translation (article_id);