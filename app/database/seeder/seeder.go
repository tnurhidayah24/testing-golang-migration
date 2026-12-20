package seeder

import "gorm.io/gorm"

func Seed(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := SeedArticle(tx); err != nil {
			return err
		}
		// generate:seed
		return nil
	})
}
