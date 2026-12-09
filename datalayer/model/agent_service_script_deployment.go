package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AgentServiceScriptDeployment 服务脚本下发（原 effect）。
type AgentServiceScriptDeployment struct {
	ID        bson.ObjectID   `bson:"_id,omitempty"        json:"id"`
	IDV1      int64           `bson:"idv1"                 json:"idv1"`    // 旧 submit_id（批次号）
	Name      string          `bson:"name"                 json:"name"`    // 全局唯一
	Tags      []string        `bson:"tags"                 json:"tags"`    // 旧 tag 列去重
	Scripts   []bson.ObjectID `bson:"scripts"              json:"scripts"` // 脚本 _id 去重
	Enabled   bool            `bson:"enabled"              json:"enabled"`
	Revision  int64           `bson:"revision"             json:"revision"` // 修订号（乐观锁），从 1 开始
	CreatedBy Operator        `bson:"created_by"           json:"created_by"`
	UpdatedBy Operator        `bson:"updated_by"           json:"updated_by"`
	CreatedAt time.Time       `bson:"created_at,omitempty" json:"created_at"`
	UpdatedAt time.Time       `bson:"updated_at,omitempty" json:"updated_at"`
}

func (AgentServiceScriptDeployment) CollectionInfo() (string, string) {
	return "agent_service_script_deployment", "服务脚本下发"
}
