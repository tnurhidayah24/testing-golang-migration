package article

import "time"

type ArticleTranslation struct {
	ID        int       `gorm:"primaryKey;type:serial" json:"id"`
	ArticleID int       `gorm:"not null;index" json:"article_id"`
	Locale    string    `gorm:"size:10;not null" json:"locale"`
	Slug      string    `gorm:"size:180;not null" json:"slug"`
	Title     string    `gorm:"size:200;not null" json:"title"`
	Excerpt   string    `gorm:"type:text;not null;default:''" json:"excerpt"`
	Content   string    `gorm:"type:text;not null;default:''" json:"content"`
	CreatedAt time.Time `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null;default:now()" json:"updated_at"`
}

func (ArticleTranslation) TableName() string { return "article.article_translation" }
