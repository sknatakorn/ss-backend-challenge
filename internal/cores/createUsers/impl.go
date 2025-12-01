package createUsers

import (
	"context"
	"ss-backend-challenge/internal/ports/createUsersDb"

	"golang.org/x/crypto/bcrypt"
)

type service struct {
	createUsersDb createUsersDb.Port
}

func NewService(createUsersDb createUsersDb.Port) Service {
	return &service{createUsersDb: createUsersDb}
}

func (s service) Execute(ctx context.Context, req Request) (*Response, error) {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	response, err := s.createUsersDb.Execute(ctx, buildRequest(req, string(hashPassword)))
	if err != nil {
		return nil, err
	}
	return buildResponse(response), err
}

func buildRequest(req Request, hashPassword string) createUsersDb.Request {
	return createUsersDb.Request{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashPassword,
	}
}

func buildResponse(res *createUsersDb.Response) *Response {
	return &Response{
		Id: res.Id,
	}
}
