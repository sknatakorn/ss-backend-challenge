package getUsersDb

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type adapterDb struct {
	collection *mongo.Collection
}

func NewAdapterDb(db *mongo.Collection) Port {
	return &adapterDb{db}
}

func (a adapterDb) Execute(ctx context.Context) ([]Response, error) {

	cursor, err := a.collection.Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []Response
	for cursor.Next(ctx) {
		var u Response
		if err := cursor.Decode(&u); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil

}
