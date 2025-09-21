package entity

import "github.com/google/uuid"

// ID represents a unique identifier for entities
type ID = uuid.UUID

// NewID generates a new unique ID
func NewID() ID {
	return ID(uuid.New())
}

// ParseID parses a string into an ID
func ParseID(idStr string) (ID, error) {
	return uuid.Parse(idStr)
}
