package seeder

import "gorm.io/gorm"

func Seed(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// generate:seed
		return nil
	})
}
