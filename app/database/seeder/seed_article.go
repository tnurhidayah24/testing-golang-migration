package seeder

import (
	model "github.com/tnurhidayah24/testing-golang-migration/app/database/models/article"
	"gorm.io/gorm"
)

func SeedArticle(tx *gorm.DB) error {
	row := model.Article{Name: "Sample Article"}
	return tx.Table(row.TableName()).Where("name = ?", row.Name).FirstOrCreate(&row).Error
}
