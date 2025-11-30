package updateUsersById

import "context"

type Service interface {
	Execute(context.Context, Request) error
}

type Request struct {
	Id    string ` json:"id" validate:"required"`
	Name  string ` json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

type Response struct {
}
