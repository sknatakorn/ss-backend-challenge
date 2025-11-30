package getUsers

import (
	"context"
	"ss-backend-challenge/internal/ports/getUsersDb"
)

type Service interface {
	Execute(context.Context) ([]getUsersDb.Response, error)
}
