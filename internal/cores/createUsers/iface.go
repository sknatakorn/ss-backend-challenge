package createUsers

import "context"

type Service interface {
	Execute(context.Context, Request) (*Response, error)
}

type Request struct {
	Name     string ` json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type Response struct {
	Id string `json:"id"`
}
