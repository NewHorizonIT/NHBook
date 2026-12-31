package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/application"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/application/usecase"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/domain"
	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
)

type fakeUserRepo struct {
	domain.IUserRepository
	exists  bool
	created *domain.User
}

func (r *fakeUserRepo) CheckUserExists(context.Context, string, string) (bool, error) {
	return r.exists, nil
}

func (r *fakeUserRepo) CreateUser(_ context.Context, user *domain.User) error {
	r.created = user
	return nil
}

func TestCreateAdmin(t *testing.T) {
	tests := []struct {
		name, password string
		exists         bool
		wantErr        error
	}{
		{"new user", "password1", false, nil},
		{"taken username or email", "password1", true, domain.ErrUsernameAlreadyUsed},
		{"short password", "short", false, domain.ErrPasswordTooWeak},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepo{exists: tt.exists}
			_, err := usecase.NewCreateAdminUsecase(repo).Execute(context.Background(),
				&application.CreateUserDTO{Username: "admin", Email: "admin@example.com", Password: tt.password})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				if repo.created != nil {
					t.Error("user was saved despite the error")
				}
				return
			}
			if got := repo.created; got.Role != domain.RoleAdmin || got.Status != domain.StatusActive || auth.ComparePassword(got.Password, tt.password) != nil {
				t.Errorf("saved role=%s status=%s, want ADMIN/ACTIVE with a hashed password", got.Role, got.Status)
			}
		})
	}
}
