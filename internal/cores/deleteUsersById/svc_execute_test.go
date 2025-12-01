package deleteUsersById

import (
	"context"
	"errors"
	"ss-backend-challenge/internal/ports/deleteUsersByIdDb"
	"testing"
)

func TestUserService_DeleteUserById_Success(t *testing.T) {
	mockRepo := deleteUsersByIdDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req deleteUsersByIdDb.Request) error {
			return nil
		},
	}

	service := NewService(mockRepo)

	err := service.Execute(context.Background(), Request{Id: "123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestUserServiceDeleteUserById_Error(t *testing.T) {
	mockRepo := deleteUsersByIdDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req deleteUsersByIdDb.Request) error {
			return errors.New("db error")
		},
	}

	service := NewService(mockRepo)

	err := service.Execute(context.Background(), Request{Id: "123"})
	if err == nil {
		t.Fatal("expected db error but got nil")
	}
}
