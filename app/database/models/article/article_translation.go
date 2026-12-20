package article

import "time"

type ArticleTranslation struct {
	ID        int       `gorm:"primaryKey;type:serial"`
	ArticleID int       `gorm:"not null;index"`
	Locale    string    `gorm:"size:10;not null"`
	Slug      string    `gorm:"size:180;not null"`
	Title     string    `gorm:"size:200;not null"`
	Excerpt   string    `gorm:"type:text;not null;default:''"`
	Content   string    `gorm:"type:text;not null;default:''"`
	CreatedAt time.Time `gorm:"not null;default:now()"`
	UpdatedAt time.Time `gorm:"not null;default:now()"`
}

func (ArticleTranslation) TableName() string { return "article.article_translation" }