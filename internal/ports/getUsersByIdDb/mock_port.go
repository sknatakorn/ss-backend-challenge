package getUsersByIdDb

import "context"

type MockUserRepo struct {
	ExecuteFn func(ctx context.Context, req Request) (*Response, error)
}

func (m MockUserRepo) Execute(ctx context.Context, req Request) (*Response, error) {
	return m.ExecuteFn(ctx, req)
}
