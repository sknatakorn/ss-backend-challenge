package getUsers

import (
	"context"
	"errors"
	"ss-backend-challenge/internal/ports/getUsersDb"
	"testing"
)

func TestUserService_GetUsers_Success(t *testing.T) {

	mockRepo := getUsersDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context) ([]getUsersDb.Response, error) {
			return []getUsersDb.Response{}, nil
		},
	}

	service := NewService(mockRepo)

	_, err := service.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

}
func TestUserService_GetUsers_Error(t *testing.T) {
	mockRepo := getUsersDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context) ([]getUsersDb.Response, error) {
			return nil, errors.New("db error")
		},
	}

	service := NewService(mockRepo)

	_, err := service.Execute(context.Background())
	if err == nil {
		t.Fatal("expected db error but got nil")
	}
}
