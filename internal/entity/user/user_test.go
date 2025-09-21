package user

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewUser(t *testing.T) {
	user, err := NewUser("testuser", "j@j.com", "password123")
	assert.Nil(t, err)
	assert.NotEmpty(t, user.ID)
	assert.Equal(t, "testuser", user.Username)
	assert.Equal(t, "j@j.com", user.Email)
	assert.NotEqual(t, "password123", user.Password) // Password should be hashed
}

func TestValidatePassword(t *testing.T) {
	user, err := NewUser("testuser", "j@j.com", "password123")
	assert.Nil(t, err)
	assert.True(t, user.ValidatePassword("password123"))
	assert.False(t, user.ValidatePassword("wrongpassword"))
	assert.False(t, user.ValidatePassword(""))
}
