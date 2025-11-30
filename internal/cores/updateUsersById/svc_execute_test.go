package updateUsersById

import (
	"context"
	"errors"
	"ss-backend-challenge/internal/ports/updateUsersByIdDb"
	"testing"
)

func TestUserService_updateUserById_Success(t *testing.T) {
	mockRepo := updateUsersByIdDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req updateUsersByIdDb.Request) error {
			return nil
		},
	}

	service := NewService(mockRepo)

	err := service.Execute(context.Background(), Request{Id: "123", Name: "test", Email: "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestUserService_updateUserById_Error(t *testing.T) {
	mockRepo := updateUsersByIdDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req updateUsersByIdDb.Request) error {
			return errors.New("db error")
		},
	}

	service := NewService(mockRepo)

	err := service.Execute(context.Background(), Request{Id: "123", Name: "test", Email: "test"})
	if err == nil {
		t.Fatal("expected db error but got nil")
	}
}
