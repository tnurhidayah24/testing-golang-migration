package auth

import "time"

type User struct {
	ID           uint64 `gorm:"primaryKey"`
	Email        string `gorm:"uniqueIndex;not null"`
	Role         string `gorm:"not null;default:user"`
	Salt         []byte `gorm:"not null"`
	PasswordHash []byte `gorm:"not null"`
}

func (User) TableName() string { return "auth.users" }

type Session struct {
	ID        string    `gorm:"primaryKey"`
	UserID    uint64    `gorm:"index;not null"`
	User      User      `gorm:"constraint:OnDelete:CASCADE"`
	ExpiresAt time.Time `gorm:"not null;index"`
	RevokedAt *time.Time
}

func (Session) TableName() string { return "auth.sessions" }

type RefreshToken struct {
	Hash      string  `gorm:"primaryKey"`
	SessionID string  `gorm:"index;not null"`
	Session   Session `gorm:"constraint:OnDelete:CASCADE"`
	Used      bool    `gorm:"not null"`
}

func (RefreshToken) TableName() string { return "auth.refresh_tokens" }
