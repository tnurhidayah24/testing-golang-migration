ALTER TABLE "article".mod_article
    ADD COLUMN category_id integer REFERENCES "article".category(id) ON DELETE SET NULL;

CREATE INDEX idx_mod_article_category_id ON "article".mod_article (category_id);

-- Restore at most one category per article when rolling back to the single-category schema.
UPDATE "article".mod_article a
SET category_id = sub.category_id
FROM (
    SELECT article_id, MIN(category_id) AS category_id
    FROM "article".article_category
    GROUP BY article_id
) AS sub
WHERE a.id = sub.article_id;

DROP INDEX IF EXISTS "article".idx_article_category_category_id;
DROP TABLE IF EXISTS "article".article_category RESTRICT;
