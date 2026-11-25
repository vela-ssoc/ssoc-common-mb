package repository

import (
	"context"

	"github.com/vela-ssoc/ssoc-common-mb/datalayer/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type AIChatSkill interface {
	Collection[model.AIChatSkill]
}

func NewAIChatSkill(db *mongo.Database, opts ...options.Lister[options.CollectionOptions]) AIChatSkill {
	coll := NewCollection[model.AIChatSkill](db, opts...)

	return &aiChatSkill{
		Collection: coll,
	}
}

type aiChatSkill struct {
	Collection[model.AIChatSkill]
}

func (c aiChatSkill) CreateIndex(ctx context.Context, opts ...options.Lister[options.CreateIndexesOptions]) ([]string, error) {
	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "front_matter.name", Value: 1}}, Options: options.Index().SetUnique(true)},
	}

	return c.Indexes().CreateMany(ctx, indexes, opts...)
}
