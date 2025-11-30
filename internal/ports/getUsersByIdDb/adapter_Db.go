package getUsersByIdDb

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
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

	oid, err := primitive.ObjectIDFromHex(req.Id)
	if err != nil {
		return nil, err
	}

	var user Response
	err = a.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil

}
