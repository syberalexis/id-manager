package storage

import (
	"errors"
	"time"

	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
	"gorm.io/gorm"
)

// UserRepository persists human accounts.
type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Insert(u *domain.User) (*domain.User, error) {
	if err := r.db.Create(u).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperr.Duplicate(u.Email)
		}
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) FindByEmail(email string) (*domain.User, error) {
	var u domain.User
	err := r.db.Where("email = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindAll() ([]domain.User, error) {
	var out []domain.User
	err := r.db.Order("id").Find(&out).Error
	return out, err
}

func (r *UserRepository) Count() (int64, error) {
	var n int64
	err := r.db.Model(&domain.User{}).Count(&n).Error
	return n, err
}

func (r *UserRepository) CountByRole(role domain.Role) (int64, error) {
	var n int64
	err := r.db.Model(&domain.User{}).Where("role = ?", role).Count(&n).Error
	return n, err
}

func (r *UserRepository) UpdateRole(id int64, role domain.Role) error {
	return r.db.Model(&domain.User{}).Where("id = ?", id).Update("role", role).Error
}

func (r *UserRepository) UpdatePassword(id int64, hash string) error {
	return r.db.Model(&domain.User{}).Where("id = ?", id).Update("password_hash", hash).Error
}

func (r *UserRepository) DeleteByID(id int64) (bool, error) {
	res := r.db.Delete(&domain.User{}, id)
	return res.RowsAffected > 0, res.Error
}

// TokenRepository persists API tokens (only their hashes).
type TokenRepository struct {
	db *gorm.DB
}

func NewTokenRepository(db *gorm.DB) *TokenRepository {
	return &TokenRepository{db: db}
}

func (r *TokenRepository) Insert(t *domain.APIToken) (*domain.APIToken, error) {
	if err := r.db.Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TokenRepository) FindByHash(hash string) (*domain.APIToken, error) {
	var t domain.APIToken
	err := r.db.Where("token_hash = ?", hash).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TokenRepository) FindAll() ([]domain.APIToken, error) {
	var out []domain.APIToken
	err := r.db.Order("id").Find(&out).Error
	return out, err
}

func (r *TokenRepository) TouchLastUsed(id int64, at time.Time) {
	// best-effort; ignore errors so a stat update never fails a request
	r.db.Model(&domain.APIToken{}).Where("id = ?", id).Update("last_used_at", at)
}

func (r *TokenRepository) DeleteByID(id int64) (bool, error) {
	res := r.db.Delete(&domain.APIToken{}, id)
	return res.RowsAffected > 0, res.Error
}
