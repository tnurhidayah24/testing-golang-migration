CREATE TABLE "article".article_category (
    article_id integer NOT NULL REFERENCES "article".mod_article(id) ON DELETE CASCADE,
    category_id integer NOT NULL REFERENCES "article".category(id) ON DELETE CASCADE,
    PRIMARY KEY (article_id, category_id)
);

CREATE INDEX idx_article_category_category_id ON "article".article_category (category_id);

-- Migrate any existing single category_id values into the pivot table before dropping the column.
INSERT INTO "article".article_category (article_id, category_id)
SELECT id, category_id
FROM "article".mod_article
WHERE category_id IS NOT NULL
ON CONFLICT DO NOTHING;

DROP INDEX IF EXISTS "article".idx_mod_article_category_id;

ALTER TABLE "article".mod_article
    DROP COLUMN IF EXISTS category_id;
