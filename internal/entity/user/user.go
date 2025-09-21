package user

import (
	"github.com/mehrthur-teste/api.golang.template-one/pkg/entity"
	"golang.org/x/crypto/bcrypt"
)

// User represents a user in the system
type User struct {
	ID       entity.ID `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	Password string    `json:"-"` // Exclude password from JSON responses
}

// NewUser creates a new User instance
func NewUser(username, email, password string) (*User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:       entity.NewID(),
		Username: username,
		Email:    email,
		Password: string(hash),
	}, nil
}

// CheckPassword verifies the provided password against the stored hash
func (u *User) ValidatePassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}
