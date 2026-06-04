package storage

import (
	"errors"

	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
	"gorm.io/gorm"
)

// IdentifierRepository persists identifiers. It relies on the unique constraint rather than a prior
// read to stay correct under concurrency.
type IdentifierRepository struct {
	db *gorm.DB
}

func NewIdentifierRepository(db *gorm.DB) *IdentifierRepository {
	return &IdentifierRepository{db: db}
}

// Insert persists a new identifier, returning *apperr.Error (Duplicate) if the value already exists.
func (r *IdentifierRepository) Insert(id *domain.Identifier) (*domain.Identifier, error) {
	if err := r.db.Create(id).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperr.Duplicate(id.Value)
		}
		return nil, err
	}
	return id, nil
}

func (r *IdentifierRepository) FindAll() ([]domain.Identifier, error) {
	var out []domain.Identifier
	err := r.db.Order("id").Find(&out).Error
	return out, err
}

func (r *IdentifierRepository) FindByID(id int64) (*domain.Identifier, error) {
	var found domain.Identifier
	err := r.db.First(&found, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &found, nil
}

func (r *IdentifierRepository) ExistsByValue(value string) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Identifier{}).Where("id_value = ?", value).Count(&count).Error
	return count > 0, err
}

// DeleteByID returns true if a row was deleted, false if none matched.
func (r *IdentifierRepository) DeleteByID(id int64) (bool, error) {
	res := r.db.Delete(&domain.Identifier{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

// BlockedPatternRepository persists the global exclusion list.
type BlockedPatternRepository struct {
	db *gorm.DB
}

func NewBlockedPatternRepository(db *gorm.DB) *BlockedPatternRepository {
	return &BlockedPatternRepository{db: db}
}

func (r *BlockedPatternRepository) Insert(bp *domain.BlockedPattern) (*domain.BlockedPattern, error) {
	if err := r.db.Create(bp).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperr.Duplicate(bp.Pattern)
		}
		return nil, err
	}
	return bp, nil
}

func (r *BlockedPatternRepository) FindAll() ([]domain.BlockedPattern, error) {
	var out []domain.BlockedPattern
	err := r.db.Order("id").Find(&out).Error
	return out, err
}

func (r *BlockedPatternRepository) DeleteByID(id int64) (bool, error) {
	res := r.db.Delete(&domain.BlockedPattern{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
