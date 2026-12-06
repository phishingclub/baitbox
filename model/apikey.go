package model

import (
	"errors"
	"strings"
	"unicode"
)

// MaxAPIKeyName is the longest API key name.
const MaxAPIKeyName = 128

// ErrInvalidAPIKeyName is returned for an API key name that is empty, too long
// or holds control characters.
var ErrInvalidAPIKeyName = errors.New("the key name must be 1 to 128 characters with no control characters")

// APIKey is the validatable form of a new API key.
type APIKey struct {
	Name string
}

// Validate checks the name. It is only a label, shown in the key list and in
// audit lines, so control characters are refused to keep those lines whole.
func (k APIKey) Validate() error {
	n := strings.TrimSpace(k.Name)
	if n == "" || len(n) > MaxAPIKeyName {
		return ErrInvalidAPIKeyName
	}
	for _, r := range n {
		if unicode.IsControl(r) {
			return ErrInvalidAPIKeyName
		}
	}
	return nil
}
