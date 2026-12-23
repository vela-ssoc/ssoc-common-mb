package repository

import (
	"context"

	"github.com/vela-ssoc/ssoc-common-mb/datalayer/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type AgentTaskReport interface {
	Collection[model.AgentTaskReport]
}

func NewAgentTaskReport(db *mongo.Database, opts ...options.Lister[options.CollectionOptions]) AgentTaskReport {
	coll := NewCollection[model.AgentTaskReport](db, opts...)

	return &agentTaskReport{
		Collection: coll,
	}
}

type agentTaskReport struct {
	Collection[model.AgentTaskReport]
}

func (c *agentTaskReport) CreateIndex(ctx context.Context, opts ...options.Lister[options.CreateIndexesOptions]) ([]string, error) {
	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "target_id", Value: 1}}},
		{
			Keys:    bson.D{{Key: "target_id", Value: 1}, {Key: "script_id", Value: 1}},
			Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{"script_id": bson.M{"$exists": true}}),
		},
	}

	return c.Indexes().CreateMany(ctx, indexes, opts...)
}
