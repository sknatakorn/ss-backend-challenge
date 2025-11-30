package createUsersDb

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Port interface {
	Execute(ctx context.Context, req Request) (*Response, error)
}
type Request struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name      string             `json:"name" bson:"name"`
	Email     string             `json:"email" bson:"email"`
	Password  string             `json:"-" bson:"password"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
}

type Response struct {
	Id string
}

func (Request) TableName() string {
	return "tbl_Users"
}
