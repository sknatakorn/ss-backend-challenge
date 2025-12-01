package getUsers

import (
	"context"
	"ss-backend-challenge/internal/ports/getUsersDb"
)

type service struct {
	getUsersDb getUsersDb.Port
}

func NewService(getUsersDb getUsersDb.Port) Service {
	return &service{getUsersDb: getUsersDb}
}

func (s service) Execute(ctx context.Context) ([]getUsersDb.Response, error) {
	users, err := s.getUsersDb.Execute(ctx)

	if err != nil {
		return nil, err
	}
	return users, nil
}
