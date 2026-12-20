-- TODO: review impact on existing data before writing rollback SQL.
DROP INDEX IF EXISTS "article".idx_article_translation_article_id;
DROP TABLE IF EXISTS "article".article_translation RESTRICT;

DROP INDEX IF EXISTS "article".idx_mod_article_status_published_at;
DROP INDEX IF EXISTS "article".idx_mod_article_category_id;

ALTER TABLE "article".mod_article
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS published_at,
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS category_id;

DROP TABLE IF EXISTS "article".category RESTRICT;