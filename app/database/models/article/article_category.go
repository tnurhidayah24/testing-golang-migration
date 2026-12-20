package article

type ArticleCategory struct {
	ArticleID  int `gorm:"primaryKey;column:article_id"`
	CategoryID int `gorm:"primaryKey;column:category_id"`
}

func (ArticleCategory) TableName() string { return "article.article_category" }
