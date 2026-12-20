package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	model "github.com/tnurhidayah24/testing-golang-migration/app/database/models/auth"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

var ErrDenied = errors.New("invalid credentials or session")

func storageError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return exception.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return exception.ErrConflict
	}
	return err
}

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository {
	// Do not log password material or token digests in SQL errors.
	return &Repository{db.Session(&gorm.Session{Logger: logger.Discard})}
}

func (r *Repository) CreateUser(ctx context.Context, u *model.User) error {
	return storageError(r.db.WithContext(ctx).Create(u).Error)
}
func (r *Repository) User(ctx context.Context, email string) (model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).Take(&u).Error
	return u, storageError(err)
}
func (r *Repository) Start(ctx context.Context, s model.Session, hash string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&s).Error; err != nil {
			return err
		}
		return tx.Create(&model.RefreshToken{SessionID: s.ID, Hash: hash}).Error
	})
}

func (r *Repository) ActiveRole(ctx context.Context, id string, userID uint64) (string, error) {
	var user model.User
	err := r.db.WithContext(ctx).Table("auth.users AS u").Select("u.role").
		Joins("JOIN auth.sessions AS s ON s.user_id = u.id").
		Where("s.id = ? AND u.id = ? AND s.revoked_at IS NULL AND s.expires_at > ?", id, userID, time.Now()).
		Take(&user).Error
	return user.Role, storageError(err)
}

func (r *Repository) SetRole(ctx context.Context, email, role string) error {
	result := r.db.WithContext(ctx).Model(&model.User{}).Where("email = ?", email).Update("role", role)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return exception.ErrNotFound
	}
	return nil
}

func revoke(db *gorm.DB, id string) error {
	return db.Model(&model.Session{}).Where("id = ? AND revoked_at IS NULL", id).Update("revoked_at", time.Now()).Error
}
func (r *Repository) Revoke(ctx context.Context, id string) error {
	return revoke(r.db.WithContext(ctx), id)
}

// Serialize rotation per session. A replay revokes the whole session, including
// the latest token. Commit that revocation before returning ErrDenied.
func (r *Repository) Rotate(ctx context.Context, oldHash, newHash string) (model.Session, error) {
	var session model.Session
	var replay bool
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var old model.RefreshToken
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("hash = ?", oldHash).Take(&old).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND revoked_at IS NULL AND expires_at > ?", old.SessionID, time.Now()).Take(&session).Error; err != nil {
			return err
		}
		if old.Used {
			replay = true
			return revoke(tx, session.ID)
		}
		if err := tx.Model(&old).Update("used", true).Error; err != nil {
			return err
		}
		return tx.Create(&model.RefreshToken{SessionID: session.ID, Hash: newHash}).Error
	})
	if replay && err == nil {
		err = ErrDenied
	}
	return session, storageError(err)
}
