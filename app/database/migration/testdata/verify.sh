#!/bin/sh
set -eu
test "${RUN_ISOLATED_DB_TEST:-}" = 1
export DB_HOST=testdb DB_PORT=5432 DB_USER=postgres DB_PASSWORD=disposable DB_NAME=starter_test DB_SSLMODE=disable
work=$(mktemp -d)
cp -R app main.go go.mod go.sum "$work/"
cd "$work"
go run . migrate up
go run . generate module ci_article
go run . migrate dry-run | grep 'CREATE TABLE "ci_article".mod_ci_article'
go run . migrate status | grep 'create_ci_article pending'
go run . migrate up
cat > app/database/models/ci_article/translation.go <<'EOF'
package ci_article

type Translation struct {
 ID uint64
 ArticleID int32 `gorm:"not null;uniqueIndex:ux_article_language"`
 Article CiArticle `gorm:"foreignKey:ArticleID;constraint:OnDelete:CASCADE"`
 Language string `gorm:"size:10;not null;uniqueIndex:ux_article_language"`
 Title string `gorm:"size:255;not null"`
}
func (Translation) TableName() string {return "ci_article.translations"}
EOF
dir=app/database/migration/modules/ci_article
go run . migrate diff ci_article --dry-run | grep 'CREATE TABLE "ci_article"."translations"'
test "$(ls "$dir" | wc -l)" -eq 2
go run . migrate diff ci_article
grep 'FOREIGN KEY' "$dir"/*_model_diff.up.sql
grep 'CREATE UNIQUE INDEX' "$dir"/*_model_diff.up.sql
go run . migrate up
go run . migrate diff | grep 'No supported'
sed -i 's/size:255/size:500/' app/database/models/ci_article/translation.go
sed -i '/ Title string/a\ Content string' app/database/models/ci_article/translation.go
go run . migrate diff ci_article
grep 'ALTER COLUMN "title" TYPE varchar(500)' "$dir"/*_model_diff.up.sql
grep 'ADD COLUMN "content"' "$dir"/*_model_diff.up.sql
go run . migrate up
go run . migrate validate
go run . migrate down
go run . migrate up
go run . generate migration ci_article first
echo 'CREATE TABLE ci_article.first (id int);' > "$(echo "$dir"/*_first.up.sql)"
echo 'DROP TABLE ci_article.first;' > "$(echo "$dir"/*_first.down.sql)"
go run . generate migration ci_article second
echo 'CREATE TABLE ci_article.second (id int); SELECT 1/0;' > "$(echo "$dir"/*_second.up.sql)"
echo 'DROP TABLE ci_article.second;' > "$(echo "$dir"/*_second.down.sql)"
if go run . migrate up; then exit 1; fi
go run . migrate status | grep 'first applied'
go run . migrate status | grep 'second pending'
echo 'CREATE TABLE ci_article.second (id int);' > "$(echo "$dir"/*_second.up.sql)"
go run . migrate up
echo '-- edited' >> "$(echo "$dir"/*_second.down.sql)"
if go run . migrate validate; then exit 1; fi
echo 'Migration CLI checks passed'
