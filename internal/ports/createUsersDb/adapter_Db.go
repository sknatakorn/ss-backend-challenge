package createUsersDb

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type adapterDb struct {
	collection *mongo.Collection
}

func NewAdapterDb(db *mongo.Collection) Port {
	return &adapterDb{db}
}

func (a adapterDb) Execute(ctx context.Context, req Request) (*Response, error) {

	req.ID = primitive.NewObjectID()
	req.CreatedAt = time.Now().UTC()

	_, err := a.collection.InsertOne(ctx, &req)
	if mongo.IsDuplicateKeyError(err) {
		return nil, errors.New("email already exists")
	}
	if err != nil {
		return nil, err
	}
	return &Response{Id: req.ID.Hex()}, nil
}
