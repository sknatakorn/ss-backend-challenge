package updateUsersById

import (
	"context"
	"ss-backend-challenge/internal/ports/updateUsersByIdDb"
)

type service struct {
	updateUsersByIdDb updateUsersByIdDb.Port
}

func NewService(updateUsersByIdDb updateUsersByIdDb.Port) Service {
	return &service{updateUsersByIdDb: updateUsersByIdDb}
}

func (s service) Execute(ctx context.Context, req Request) error {
	err := s.updateUsersByIdDb.Execute(ctx, buildRequest(req))

	if err != nil {
		return err
	}
	return nil
}

func buildRequest(req Request) updateUsersByIdDb.Request {
	return updateUsersByIdDb.Request{
		Id:    req.Id,
		Name:  req.Name,
		Email: req.Email,
	}
}
