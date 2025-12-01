package updateUsersByIdDb

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type adapterDb struct {
	collection *mongo.Collection
}

func NewAdapterDb(collection *mongo.Collection) Port {
	return &adapterDb{collection}
}

func (a adapterDb) Execute(ctx context.Context, req Request) error {
	oid, err := primitive.ObjectIDFromHex(req.Id)
	if err != nil {
		return err
	}

	updateFields := bson.M{}

	if req.Name != "" {
		updateFields["name"] = req.Name
	}

	if req.Email != "" {
		updateFields["email"] = req.Email
	}
	update := bson.M{
		"$set": updateFields,
	}

	_, err = a.collection.UpdateOne(ctx, bson.M{"_id": oid}, update)
	return err

}
