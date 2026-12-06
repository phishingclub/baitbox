package repository

import (
	"errors"
	"time"

	"github.com/phishingclub/baitbox/database"
	"gorm.io/gorm"
)

// APIKeyRepository is the data access layer for operator API keys. Only the
// sha256 of a key is stored; it is looked up by that hash.
type APIKeyRepository struct {
	db *gorm.DB
}

// NewAPIKeyRepository returns an APIKeyRepository.
func NewAPIKeyRepository(db *gorm.DB) *APIKeyRepository {
	return &APIKeyRepository{db: db}
}

// Outcomes of CreateCapped.
const (
	APIKeyCreated = iota
	// APIKeyStale: the operator is gone, or its credentials changed after the
	// request was authenticated.
	APIKeyStale
	// APIKeyCapReached: the operator already holds the most keys allowed.
	APIKeyCapReached
)

// CreateCapped inserts a key only while its operator still has the auth epoch
// the request was authenticated with and holds fewer than max keys. authEpoch
// goes up in the same transaction that deletes an operator's keys on a
// credential change, so a create that was let in before the change cannot
// write a key after it. The transaction starts with a write to the operator
// row, which takes the database write lock, so the count and the insert that
// follow cannot interleave with another create or with a credential change.
func (r *APIKeyRepository) CreateCapped(k *database.APIKey, authEpoch int64, max int) (int, error) {
	outcome := APIKeyStale
	err := r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&database.Operator{}).Where("id = ? AND auth_epoch = ?", k.OperatorID, authEpoch).
			UpdateColumn("auth_epoch", authEpoch)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		var n int64
		if err := tx.Model(&database.APIKey{}).Where("operator_id = ?", k.OperatorID).Count(&n).Error; err != nil {
			return err
		}
		if n >= int64(max) {
			outcome = APIKeyCapReached
			return nil
		}
		outcome = APIKeyCreated
		return tx.Create(k).Error
	})
	if err != nil {
		return APIKeyStale, err
	}
	return outcome, nil
}

// FindByHash returns the key with the given hash, or nil when none matches.
func (r *APIKeyRepository) FindByHash(hash string) (*database.APIKey, error) {
	var k database.APIKey
	err := r.db.Where("key_hash = ?", hash).First(&k).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &k, nil
}

// FindOperator returns the operator with the id, or nil when none.
func (r *APIKeyRepository) FindOperator(id string) (*database.Operator, error) {
	var op database.Operator
	err := r.db.Where("id = ?", id).First(&op).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &op, nil
}

// UpdateLastUsed stamps a key's last used time.
func (r *APIKeyRepository) UpdateLastUsed(id string, at time.Time) error {
	return r.db.Model(&database.APIKey{}).Where("id = ?", id).UpdateColumn("last_used_at", at).Error
}

// ListByOperator returns an operator's keys, newest first.
func (r *APIKeyRepository) ListByOperator(operatorID string) ([]database.APIKey, error) {
	var keys []database.APIKey
	err := r.db.Where("operator_id = ?", operatorID).Order("created_at DESC").Find(&keys).Error
	return keys, err
}

// DeleteOwned removes the key with the id when it belongs to the operator and
// returns how many rows were deleted.
func (r *APIKeyRepository) DeleteOwned(id, operatorID string) (int64, error) {
	res := r.db.Where("id = ? AND operator_id = ?", id, operatorID).Delete(&database.APIKey{})
	return res.RowsAffected, res.Error
}
