package authLoginDb

import "context"

type Port interface {
	Execute(ctx context.Context, req Request) (*Response, error)
}

type Request struct {
	Email string
}

type Response struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	CreateAt string `json:"createAt"`
}

func (Response) TableName() string {
	return "tbl_Users"
}
