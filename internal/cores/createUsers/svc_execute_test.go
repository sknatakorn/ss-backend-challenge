package createUsers

import (
	"context"
	"errors"
	"ss-backend-challenge/internal/ports/createUsersDb"
	"testing"
)

func TestUserService_CreateUser_Success(t *testing.T) {

	mockRepo := createUsersDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req createUsersDb.Request) (*createUsersDb.Response, error) {
			return &createUsersDb.Response{Id: "test"}, nil
		},
	}

	service := NewService(mockRepo)

	res, err := service.Execute(context.Background(), Request{Name: "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Id != "test" {
		t.Errorf("expected Id test, got %s", res.Id)
	}
}
func TestUserService_CreateUser_Error(t *testing.T) {
	mockRepo := createUsersDb.MockUserRepo{
		ExecuteFn: func(ctx context.Context, req createUsersDb.Request) (*createUsersDb.Response, error) {
			return nil, errors.New("db error")
		},
	}

	service := NewService(mockRepo)

	_, err := service.Execute(context.Background(), Request{Name: "test"})
	if err == nil {
		t.Fatal("expected db error but got nil")
	}
}
