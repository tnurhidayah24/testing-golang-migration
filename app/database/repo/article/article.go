package article

import (
	"context"
	"errors"
	model "github.com/tnurhidayah24/testing-golang-migration/app/database/models/article"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	"github.com/tnurhidayah24/testing-golang-migration/app/validation"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) table(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table(model.Article{}.TableName())
}

func (r *Repository) Get(ctx context.Context, id int) (*model.Article, error) {
	var row model.Article
	err := r.table(ctx).First(&row, id).Error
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
	err := db.Offset((q.Page - 1) * q.Limit).Limit(q.Limit).Find(&rows).Error
	return rows, total, err
}

func (r *Repository) Save(ctx context.Context, id int, name string) (*model.Article, error) {
	row := model.Article{ID: id, Name: name}
	db := r.table(ctx)
	if id == 0 {
		return &row, db.Create(&row).Error
	}
	result := db.Model(&row).Update("name", name)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, exception.ErrNotFound
	}
	return &row, nil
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
