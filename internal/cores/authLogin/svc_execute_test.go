package authLogin

import (
	"context"
	"errors"
	"ss-backend-challenge/internal/ports/authLoginDb"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestUserService_login_Success(t *testing.T) {
	password := "secret123"
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	mockRepo := authLoginDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req authLoginDb.Request) (*authLoginDb.Response, error) {
			return &authLoginDb.Response{Email: "test", Password: string(hashed)}, nil
		},
	}

	service := NewService(mockRepo)

	res, err := service.Execute(context.Background(), Request{Email: "test", Password: password})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Email != "test" {
		t.Errorf("expected Email test, got %s", res.Email)
	}
}
func TestUserService_login_Error(t *testing.T) {
	mockRepo := authLoginDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req authLoginDb.Request) (*authLoginDb.Response, error) {
			return nil, errors.New("db error")
		},
	}

	service := NewService(mockRepo)

	_, err := service.Execute(context.Background(), Request{Email: "test"})
	if err == nil {
		t.Fatal("expected db error but got nil")
	}
}
func TestUserService_login_Wrong_Pass(t *testing.T) {
	password := "secret123"
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	mockRepo := authLoginDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req authLoginDb.Request) (*authLoginDb.Response, error) {
			return &authLoginDb.Response{Email: "test", Password: string(hashed)}, nil
		},
	}

	service := NewService(mockRepo)

	_, err := service.Execute(context.Background(), Request{Email: "test", Password: "secret124"})
	if err == nil {
		t.Fatal("expected error but got nil")
	}

	if err.Error() != "invalid credentials" {
		t.Fatalf("expected 'invalid credentials', got %v", err)
	}

}
