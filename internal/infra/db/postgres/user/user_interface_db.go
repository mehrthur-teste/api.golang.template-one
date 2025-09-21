package user

import entity "github.com/mehrthur-teste/api.golang.template-one/internal/entity/user"

type UserInterface interface {
	Create(user *entity.User) error
	FindByEmail(emaild string) (*entity.User, error)
}
