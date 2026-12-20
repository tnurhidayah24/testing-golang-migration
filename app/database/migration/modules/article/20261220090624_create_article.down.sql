-- Rollback deletes all module data. Back up the table before proceeding.
DROP TABLE IF EXISTS "article".mod_article RESTRICT;
DROP SCHEMA IF EXISTS "article" RESTRICT;
