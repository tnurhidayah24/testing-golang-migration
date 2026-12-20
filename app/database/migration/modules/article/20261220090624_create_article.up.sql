CREATE SCHEMA IF NOT EXISTS "article";
CREATE TABLE "article".mod_article (
 id serial PRIMARY KEY,
 name varchar(150) NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
