package getUsersById

import (
	"context"
	"errors"
	"ss-backend-challenge/internal/ports/getUsersByIdDb"
	"testing"
)

func TestUserService_GetUserById_Success(t *testing.T) {

	mockRepo := getUsersByIdDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req getUsersByIdDb.Request) (*getUsersByIdDb.Response, error) {
			return &getUsersByIdDb.Response{Email: "test"}, nil
		},
	}

	service := NewService(mockRepo)

	res, err := service.Execute(context.Background(), Request{Id: "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Email != "test" {
		t.Errorf("expected Email test, got %s", res.Email)
	}
}
func TestUserService_GetUserById_Error(t *testing.T) {
	mockRepo := getUsersByIdDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req getUsersByIdDb.Request) (*getUsersByIdDb.Response, error) {
			return nil, errors.New("db error")
		},
	}

	service := NewService(mockRepo)

	_, err := service.Execute(context.Background(), Request{Id: "test"})
	if err == nil {
		t.Fatal("expected db error but got nil")
	}
}
