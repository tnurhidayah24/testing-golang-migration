package article

import (
	"context"
	"time"

	model "github.com/tnurhidayah24/testing-golang-migration/app/database/models/article"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
)

func (r *Repository) ListCategories(ctx context.Context) ([]model.Category, error) {
	rows := []model.Category{}
	err := r.db.WithContext(ctx).Table(model.Category{}.TableName()).Order("slug ASC").Find(&rows).Error
	return rows, err
}

func (r *Repository) SaveCategory(ctx context.Context, id int, slug, name string) (*model.Category, error) {
	now := time.Now().UTC()
	db := r.db.WithContext(ctx).Table(model.Category{}.TableName())
	if id == 0 {
		row := model.Category{Slug: slug, Name: name, CreatedAt: now, UpdatedAt: now}
		if err := db.Create(&row).Error; err != nil {
			return nil, mapConflict(err)
		}
		return &row, nil
	}
	result := db.Where("id = ?", id).Updates(map[string]any{
		"slug":       slug,
		"name":       name,
		"updated_at": now,
	})
	if result.Error != nil {
		return nil, mapConflict(result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, exception.ErrNotFound
	}
	var row model.Category
	if err := db.First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) DeleteCategory(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Table(model.Category{}.TableName()).Delete(&model.Category{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return exception.ErrNotFound
	}
	return nil
}
