package article

type Article struct {
	ID   int    `gorm:"primaryKey;type:serial"`
	Name string `gorm:"size:150;not null"`
}

func (Article) TableName() string { return "article.mod_article" }
