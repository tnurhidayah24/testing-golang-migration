package article

import "time"

type Category struct {
	ID        int       `gorm:"primaryKey;type:serial"`
	Slug      string    `gorm:"size:100;not null;uniqueIndex"`
	Name      string    `gorm:"size:100;not null"`
	CreatedAt time.Time `gorm:"not null;default:now()"`
	UpdatedAt time.Time `gorm:"not null;default:now()"`
}

func (Category) TableName() string { return "article.category" }