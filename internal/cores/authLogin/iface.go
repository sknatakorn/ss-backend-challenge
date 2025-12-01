package authLogin

import (
	"context"
	"time"
)

type Service interface {
	Execute(context.Context, Request) (*Response, error)
}

type Request struct {
	Email    string ` json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type Response struct {
	Id       string    ` json:"id"`
	Name     string    ` json:"name"`
	Email    string    `json:"email"`
	CreateAt time.Time `json:"createAt"`
}
