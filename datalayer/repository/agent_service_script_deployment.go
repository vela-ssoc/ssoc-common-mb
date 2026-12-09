package repository

import (
	"context"

	"github.com/vela-ssoc/ssoc-common-mb/datalayer/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type AgentServiceScriptDeployment interface {
	Collection[model.AgentServiceScriptDeployment]
}

func NewAgentServiceScriptDeployment(db *mongo.Database, opts ...options.Lister[options.CollectionOptions]) AgentServiceScriptDeployment {
	coll := NewCollection[model.AgentServiceScriptDeployment](db, opts...)

	return &agentServiceScriptDeployment{
		Collection: coll,
	}
}

type agentServiceScriptDeployment struct {
	Collection[model.AgentServiceScriptDeployment]
}

func (c *agentServiceScriptDeployment) CreateIndex(ctx context.Context, opts ...options.Lister[options.CreateIndexesOptions]) ([]string, error) {
	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "name", Value: 1}}, Options: options.Index().SetUnique(true)}, // 下发名称全局唯一。
		{Keys: bson.D{{Key: "enabled", Value: 1}, {Key: "tags", Value: 1}}},               // broker 热路径：按节点标签查询启用中的下发。
		{Keys: bson.D{{Key: "scripts", Value: 1}, {Key: "enabled", Value: 1}}},            // 反向查询：某个脚本被哪些启用中的下发引用。
	}

	return c.Indexes().CreateMany(ctx, indexes, opts...)
}
