package deleteUsersById

import "context"

type Service interface {
	Execute(context.Context, Request) error
}

type Request struct {
	Id string `json:"id" validate:"required"`
}

type Response struct {
}
