package usecase_test

import (
	"testing"
	"time"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/auth/usecase"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepo struct {
	user *entity.User
	err  error
}

func (m *mockUserRepo) GetUserByEmail(email string) (*entity.User, error) {
	return m.user, m.err
}

func TestAuth_Login_Success(t *testing.T) {
	password := "password"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	repo := &mockUserRepo{
		user: &entity.User{
			ID:           "1",
			Email:        "test@test.com",
			PasswordHash: string(hash),
		},
	}

	auth := usecase.NewAuthUsecase(repo, []byte("secret"), time.Hour)

	token, user, err := auth.Login("test@test.com", password)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if token == "" {
		t.Fatal("expected token")
	}

	if user.ID != "1" {
		t.Fatal("wrong user")
	}
}

func TestAuth_Login_InvalidPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)

	repo := &mockUserRepo{
		user: &entity.User{
			ID:           "1",
			PasswordHash: string(hash),
		},
	}

	auth := usecase.NewAuthUsecase(repo, []byte("secret"), time.Hour)

	_, _, err := auth.Login("test@test.com", "wrong")

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAuth_Login_UserNotFound(t *testing.T) {
	repo := &mockUserRepo{
		user: &entity.User{},
	}

	auth := usecase.NewAuthUsecase(repo, []byte("secret"), time.Hour)

	_, _, err := auth.Login("test@test.com", "password")

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAuth_ValidateToken(t *testing.T) {
	password := "password"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	repo := &mockUserRepo{
		user: &entity.User{
			ID:           "1",
			PasswordHash: string(hash),
		},
	}

	auth := usecase.NewAuthUsecase(repo, []byte("secret"), time.Hour)

	token, _, _ := auth.Login("test@test.com", password)

	user, err := auth.ValidateToken(token)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.ID != "1" {
		t.Fatal("invalid user id")
	}
}
