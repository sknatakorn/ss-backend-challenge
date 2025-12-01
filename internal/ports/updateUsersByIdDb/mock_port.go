package updateUsersByIdDb

import (
	"context"
)

type MockUserRepo struct {
	ExecuteFn func(ctx context.Context, req Request) error
}

func (m MockUserRepo) Execute(ctx context.Context, req Request) error {
	return m.ExecuteFn(ctx, req)
}
