package usecase

import (
	"context"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/application"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/domain"
)

// CreateAdminUsecase creates an ADMIN user. It is run from the command line and has no route.
type CreateAdminUsecase struct {
	repo domain.IUserRepository
}

func NewCreateAdminUsecase(repo domain.IUserRepository) *CreateAdminUsecase {
	return &CreateAdminUsecase{repo: repo}
}

// Execute never changes an existing user: a taken username or email is an error.
func (uc *CreateAdminUsecase) Execute(ctx context.Context, dto *application.CreateUserDTO) (*domain.User, error) {
	exists, err := uc.repo.CheckUserExists(ctx, dto.Username, dto.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrUsernameAlreadyUsed
	}

	user, err := domain.NewUser(dto.Username, dto.Email, dto.Password, domain.RoleAdmin.String(), domain.StatusActive.String())
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}
