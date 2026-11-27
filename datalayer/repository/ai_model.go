package repository

import (
	"context"

	"github.com/vela-ssoc/ssoc-common-mb/datalayer/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type AIModel interface {
	Collection[model.AIModel]
}

func NewAIModel(db *mongo.Database, opts ...options.Lister[options.CollectionOptions]) AIModel {
	coll := NewCollection[model.AIModel](db, opts...)

	return &aiModel{
		Collection: coll,
	}
}

type aiModel struct {
	Collection[model.AIModel]
}

func (r *aiModel) CreateIndex(ctx context.Context, opts ...options.Lister[options.CreateIndexesOptions]) ([]string, error) {
	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "id", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "model_name", Value: 1}}},
	}

	return r.Indexes().CreateMany(ctx, indexes, opts...)
}
