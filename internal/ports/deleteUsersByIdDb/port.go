package deleteUsersByIdDb

import "context"

type Port interface {
	Execute(ctx context.Context, req Request) error
}
type Request struct {
	Id string
}

type Response struct {
}

func (Request) TableName() string {
	return "tbl_Users"
}
