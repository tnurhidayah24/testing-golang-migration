package article

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	model "github.com/tnurhidayah24/testing-golang-migration/app/database/models/article"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	"github.com/tnurhidayah24/testing-golang-migration/app/validation"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct{ db *gorm.DB }

type TranslationParams struct {
	Locale  string
	Slug    string
	Title   string
	Excerpt string
	Content string
}

type SaveParams struct {
	ID              int
	Name            string
	Status          string
	HasStatus       bool
	CategoryIDs     []int
	HasCategoryIDs  bool
	Translations    []TranslationParams
	HasTranslations bool
}

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) table(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table(model.Article{}.TableName())
}

func (r *Repository) withRelations(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Categories", func(tx *gorm.DB) *gorm.DB {
			return tx.Table(model.Category{}.TableName()).Order("slug ASC")
		}).
		Preload("Translations", func(tx *gorm.DB) *gorm.DB {
			return tx.Table(model.ArticleTranslation{}.TableName()).Order("locale ASC")
		})
}

func mapConflict(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return exception.ErrConflict
	}
	return err
}

func (r *Repository) Get(ctx context.Context, id int) (*model.Article, error) {
	var row model.Article
	err := r.withRelations(r.table(ctx)).First(&row, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, exception.ErrNotFound
	}
	return &row, err
}

func (r *Repository) List(ctx context.Context, q validation.List) ([]model.Article, int64, error) {
	rows := []model.Article{}
	db := r.table(ctx).Model(&model.Article{})
	if q.Search != "" {
		db = db.Where("strpos(lower(name),lower(?)) > 0", q.Search)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: q.Sort}, Desc: q.Order == "DESC"})
	if q.Sort != "id" {
		db = db.Order("id ASC")
	}
	err := r.withRelations(db).Offset((q.Page - 1) * q.Limit).Limit(q.Limit).Find(&rows).Error
	return rows, total, err
}

func (r *Repository) Save(ctx context.Context, params SaveParams) (*model.Article, error) {
	var saved model.Article
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		articleDB := tx.Table(model.Article{}.TableName())
		if params.ID == 0 {
			status := params.Status
			if status == "" {
				status = "draft"
			}
			row := model.Article{
				Name:      params.Name,
				Status:    status,
				CreatedAt: now,
				UpdatedAt: now,
			}
			if status == "published" {
				row.PublishedAt = &now
			}
			if err := articleDB.Create(&row).Error; err != nil {
				return mapConflict(err)
			}
			saved = row
		} else {
			var existing model.Article
			if err := articleDB.First(&existing, params.ID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return exception.ErrNotFound
				}
				return err
			}
			updates := map[string]any{
				"name":       params.Name,
				"updated_at": now,
			}
			if params.HasStatus {
				updates["status"] = params.Status
				if params.Status == "published" && existing.PublishedAt == nil {
					updates["published_at"] = now
				}
			}
			if err := articleDB.Where("id = ?", params.ID).Updates(updates).Error; err != nil {
				return mapConflict(err)
			}
			saved.ID = params.ID
		}

		if params.HasCategoryIDs {
			if len(params.CategoryIDs) > 0 {
				var count int64
				if err := tx.Table(model.Category{}.TableName()).Where("id IN ?", params.CategoryIDs).Count(&count).Error; err != nil {
					return err
				}
				if int(count) != len(params.CategoryIDs) {
					return exception.ErrValidation
				}
			}
			if err := tx.Table(model.ArticleCategory{}.TableName()).Where("article_id = ?", saved.ID).Delete(&model.ArticleCategory{}).Error; err != nil {
				return err
			}
			if len(params.CategoryIDs) > 0 {
				pivots := make([]model.ArticleCategory, 0, len(params.CategoryIDs))
				for _, cid := range params.CategoryIDs {
					pivots = append(pivots, model.ArticleCategory{
						ArticleID:  saved.ID,
						CategoryID: cid,
					})
				}
				if err := tx.Table(model.ArticleCategory{}.TableName()).Create(&pivots).Error; err != nil {
					return mapConflict(err)
				}
			}
		}

		if params.HasTranslations {
			for _, t := range params.Translations {
				tr := model.ArticleTranslation{
					ArticleID: saved.ID,
					Locale:    t.Locale,
					Slug:      t.Slug,
					Title:     t.Title,
					Excerpt:   t.Excerpt,
					Content:   t.Content,
					CreatedAt: now,
					UpdatedAt: now,
				}
				err := tx.Table(model.ArticleTranslation{}.TableName()).
					Clauses(clause.OnConflict{
						Columns: []clause.Column{{Name: "article_id"}, {Name: "locale"}},
						DoUpdates: clause.Assignments(map[string]any{
							"slug":       t.Slug,
							"title":      t.Title,
							"excerpt":    t.Excerpt,
							"content":    t.Content,
							"updated_at": now,
						}),
					}).
					Create(&tr).Error
				if err != nil {
					return mapConflict(err)
				}
			}
		}

		return r.withRelations(tx.Table(model.Article{}.TableName())).First(&saved, saved.ID).Error
	})
	if err != nil {
		return nil, err
	}
	return &saved, nil
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	result := r.table(ctx).Delete(&model.Article{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return exception.ErrNotFound
	}
	return nil
}
