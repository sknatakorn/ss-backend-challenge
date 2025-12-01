package authLoginDb

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Port interface {
	Execute(ctx context.Context, req Request) (*Response, error)
}

type Request struct {
	Email string
}

type Response struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	Email     string             `bson:"email" json:"email"`
	Password  string             `bson:"password" json:"-"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

func (Response) TableName() string {
	return "tbl_Users"
}
