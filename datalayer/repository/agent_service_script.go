package repository

import (
	"context"

	"github.com/vela-ssoc/ssoc-common-mb/datalayer/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type AgentServiceScript interface {
	Collection[model.AgentServiceScript]
}

func NewAgentServiceScript(db *mongo.Database, opts ...options.Lister[options.CollectionOptions]) AgentServiceScript {
	coll := NewCollection[model.AgentServiceScript](db, opts...)

	return &agentServiceScript{
		Collection: coll,
	}
}

type agentServiceScript struct {
	Collection[model.AgentServiceScript]
}

func (c *agentServiceScript) CreateIndex(ctx context.Context, opts ...options.Lister[options.CreateIndexesOptions]) ([]string, error) {
	indexes := []mongo.IndexModel{
		// 公有脚本的 scope 缺省（索引中按 null 归组），公有名全局唯一；
		// 私有脚本按 (name, scope) 唯一，即同一 agent 内名字唯一。
		// 注意：不约束「私有名与公有名重名」，该规则仍需应用层校验。
		{Keys: bson.D{{Key: "name", Value: 1}, {Key: "scope", Value: 1}}, Options: options.Index().SetUnique(true)},
		// 公有列表（scope 缺省）与节点私有列表（scope = agent._id），按创建时间倒序。
		{Keys: bson.D{{Key: "scope", Value: 1}, {Key: "created_at", Value: -1}}},
	}

	return c.Indexes().CreateMany(ctx, indexes, opts...)
}
