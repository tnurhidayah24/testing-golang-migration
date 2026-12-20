package article

import "time"

type Article struct {
	ID          int        `gorm:"primaryKey;type:serial" json:"id"`
	Name        string     `gorm:"size:150;not null" json:"name"`
	Status      string     `gorm:"size:20;not null;default:draft" json:"status"`
	PublishedAt *time.Time `gorm:"" json:"published_at"`
	CreatedAt   time.Time  `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"not null;default:now()" json:"updated_at"`

	Categories   []Category           `gorm:"many2many:article.article_category;joinForeignKey:ArticleID;joinReferences:CategoryID" json:"categories"`
	Translations []ArticleTranslation `gorm:"foreignKey:ArticleID;references:ID" json:"translations"`
}

func (Article) TableName() string { return "article.mod_article" }
