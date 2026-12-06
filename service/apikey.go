package service

import (
	"errors"
	"log"
	"strings"
	"time"

	"github.com/phishingclub/baitbox/crypto"
	"github.com/phishingclub/baitbox/database"
	"github.com/phishingclub/baitbox/model"
	"github.com/phishingclub/baitbox/repository"
)

// ErrInvalidAPIKey is returned when an API key is unknown or expired, or its
// operator is gone.
var ErrInvalidAPIKey = errors.New("invalid api key")

// MaxAPIKeysPerOperator caps how many keys one operator can hold.
const MaxAPIKeysPerOperator = 20

// apiKeyStampEvery is how often a key's last used time is written, so a script
// that sends many requests does not write a row on each one.
const apiKeyStampEvery = time.Minute

// APIKeyService issues and verifies operator API keys. A key is a personal
// credential: a request that presents it acts as the operator who made it. Only
// the sha256 of a key is stored; the clear value is shown once at creation.
type APIKeyService struct {
	repo *repository.APIKeyRepository
}

// NewAPIKeyService returns an APIKeyService.
func NewAPIKeyService(repo *repository.APIKeyRepository) *APIKeyService {
	return &APIKeyService{repo: repo}
}

// ErrAPIKeyStale is returned when the operator's credentials changed, or the
// operator was deleted, after the create request was authenticated.
var ErrAPIKeyStale = errors.New("sign in again to create an API key")

// Create issues a key for the operator and returns the clear key once. The name
// is a label only. An operator can hold MaxAPIKeysPerOperator keys. authEpoch is
// the operator's auth epoch from the row the request was authenticated with,
// never a fresh read: when it is no longer current the create is refused with
// ErrAPIKeyStale, so a request let in before a password change cannot leave a
// key behind after it.
func (s *APIKeyService) Create(
	name string, expiresAt *time.Time, operatorID string, authEpoch int64,
) (string, *database.APIKey, error) {
	name = strings.TrimSpace(name)
	if err := (model.APIKey{Name: name}).Validate(); err != nil {
		return "", nil, invalid(err)
	}
	clear, hash := crypto.NewAPIKey()
	k := database.APIKey{
		KeyHash:    hash,
		Prefix:     clear[:crypto.APIKeyPrefixLen],
		Name:       name,
		OperatorID: operatorID,
		ExpiresAt:  expiresAt,
	}
	outcome, err := s.repo.CreateCapped(&k, authEpoch, MaxAPIKeysPerOperator)
	if err != nil {
		return "", nil, err
	}
	switch outcome {
	case repository.APIKeyStale:
		return "", nil, ErrAPIKeyStale
	case repository.APIKeyCapReached:
		return "", nil, invalidf("you already have %d API keys; delete one first", MaxAPIKeysPerOperator)
	}
	return clear, &k, nil
}

// Authenticate resolves a clear API key to its record and its operator. It
// refuses an unknown or expired key and a key whose operator no longer exists,
// all with ErrInvalidAPIKey, and stamps last used.
func (s *APIKeyService) Authenticate(key string) (*database.APIKey, *database.Operator, error) {
	if !crypto.IsAPIKey(key) {
		return nil, nil, ErrInvalidAPIKey
	}
	k, err := s.repo.FindByHash(crypto.HashToken(key))
	if err != nil {
		return nil, nil, err
	}
	now := time.Now()
	if k == nil || (k.ExpiresAt != nil && now.After(*k.ExpiresAt)) {
		return nil, nil, ErrInvalidAPIKey
	}
	op, err := s.repo.FindOperator(k.OperatorID)
	if err != nil {
		return nil, nil, err
	}
	if op == nil {
		return nil, nil, ErrInvalidAPIKey
	}
	if k.LastUsedAt == nil || now.Sub(*k.LastUsedAt) > apiKeyStampEvery {
		if err := s.repo.UpdateLastUsed(k.ID, now); err != nil {
			log.Printf("api key last used: %v", err)
		}
	}
	return k, op, nil
}

// List returns the operator's own keys, newest first. Hashes are never exposed
// (the json tag on the entity hides them).
func (s *APIKeyService) List(operatorID string) ([]database.APIKey, error) {
	return s.repo.ListByOperator(operatorID)
}

// Delete removes one of the operator's own keys. It returns ErrNotFound when the
// operator has no key with the id, so one operator cannot delete another's.
func (s *APIKeyService) Delete(id, operatorID string) error {
	n, err := s.repo.DeleteOwned(id, operatorID)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
