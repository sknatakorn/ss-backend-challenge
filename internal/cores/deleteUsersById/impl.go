package deleteUsersById

import (
	"context"
	"ss-backend-challenge/internal/ports/deleteUsersByIdDb"
)

type service struct {
	deleteUsersByIdDb deleteUsersByIdDb.Port
}

func NewService(deleteUsersByIdDb deleteUsersByIdDb.Port) Service {
	return &service{deleteUsersByIdDb: deleteUsersByIdDb}
}

func (s service) Execute(ctx context.Context, req Request) error {
	err := s.deleteUsersByIdDb.Execute(ctx, buildRequest(req))

	if err != nil {
		return err
	}
	return nil
}

func buildRequest(request Request) deleteUsersByIdDb.Request {
	return deleteUsersByIdDb.Request{Id: request.Id}
}
