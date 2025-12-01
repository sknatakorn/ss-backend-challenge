package getUsersById

import (
	"context"
	"ss-backend-challenge/internal/ports/getUsersByIdDb"
)

type service struct {
	getUsersByIdDb getUsersByIdDb.Port
}

func NewService(getUsersByIdDb getUsersByIdDb.Port) Service {
	return &service{getUsersByIdDb: getUsersByIdDb}
}

func (s service) Execute(ctx context.Context, req Request) (*Response, error) {
	User, err := s.getUsersByIdDb.Execute(ctx, buildRequest(req))

	if err != nil {
		return nil, err
	}
	return buildResponse(User), nil
}
func buildRequest(req Request) getUsersByIdDb.Request {
	return getUsersByIdDb.Request{
		Id: req.Id,
	}
}
func buildResponse(res *getUsersByIdDb.Response) *Response {
	return &Response{
		ID:        res.ID.Hex(),
		Name:      res.Name,
		Email:     res.Email,
		CreatedAt: res.CreatedAt,
	}
}
