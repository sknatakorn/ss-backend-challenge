package authLogin

import (
	"context"
	"errors"
	"ss-backend-challenge/internal/ports/authLoginDb"

	"golang.org/x/crypto/bcrypt"
)

type service struct {
	authLoginDb authLoginDb.Port
}

func NewService(authLoginDb authLoginDb.Port) Service {
	return &service{authLoginDb: authLoginDb}
}

func (s service) Execute(ctx context.Context, req Request) (*Response, error) {
	users, err := s.authLoginDb.Execute(ctx, buildRequest(req))

	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(users.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}
	return buildResponse(users), nil
}

func buildRequest(req Request) authLoginDb.Request {
	return authLoginDb.Request{
		Email: req.Email,
	}
}

func buildResponse(res *authLoginDb.Response) *Response {
	return &Response{
		Id:       res.ID.Hex(),
		Name:     res.Name,
		Email:    res.Email,
		CreateAt: res.CreatedAt,
	}
}
