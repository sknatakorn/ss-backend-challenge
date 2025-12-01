package getUsersDb

import "context"

type MockUserRepo struct {
	ExecuteFn func(ctx context.Context) ([]Response, error)
}

func (m MockUserRepo) Execute(ctx context.Context) ([]Response, error) {
	return m.ExecuteFn(ctx)
}
