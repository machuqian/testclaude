package utils

import (
	"github.com/google/uuid"
)

// NewUUID generates a new random UUID (v4) and returns it as a string.
func NewUUID() string {
	return uuid.New().String()
}
