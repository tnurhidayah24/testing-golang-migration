package article

import "time"

type Article struct {
	ID          int        `gorm:"primaryKey;type:serial"`
	Name        string     `gorm:"size:150;not null"`
	CategoryID  *int       `gorm:"index"`
	Status      string     `gorm:"size:20;not null;default:draft"`
	PublishedAt *time.Time `gorm:""`
	CreatedAt   time.Time  `gorm:"not null;default:now()"`
	UpdatedAt   time.Time  `gorm:"not null;default:now()"`

	Category     *Category            `gorm:"foreignKey:CategoryID;references:ID"`
	Translations []ArticleTranslation `gorm:"foreignKey:ArticleID;references:ID"`
}

func (Article) TableName() string { return "article.mod_article" }