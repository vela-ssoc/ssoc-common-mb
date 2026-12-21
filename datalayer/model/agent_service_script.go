package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AgentServiceScript 探针服务脚本（原 substance）。
// 内容由 agent 作为服务加载执行；public 可被多次下发，private 绑定单个 agent。
type AgentServiceScript struct {
	ID          bson.ObjectID `bson:"_id,omitempty"        json:"id"`
	Name        string        `bson:"name"                 json:"name"`           // 公有全局唯一；私有同节点内唯一
	Content     string        `bson:"content"              json:"content"`        // 原 chunk，Lua 正文
	Description string        `bson:"description"          json:"description"`    // 描述
	Checksum    Checksum      `bson:"checksum"             json:"checksum"`       // md5/sha1/sha256/sha512
	Scope       bson.ObjectID `bson:"scope,omitempty"      json:"scope,omitzero"` // 替代 minion_id
	Revision    int64         `bson:"revision"             json:"revision"`       // 修订号（乐观锁），从 1 开始
	CreatedBy   Operator      `bson:"created_by"           json:"created_by"`
	UpdatedBy   Operator      `bson:"updated_by"           json:"updated_by"`
	CreatedAt   time.Time     `bson:"created_at,omitempty" json:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at,omitempty" json:"updated_at"`
}

func (AgentServiceScript) CollectionInfo() (string, string) {
	return "agent_service_script", "探针服务脚本"
}

// AgentScriptFromTunnel 说明这是 SSOC 推送的配置。
const AgentScriptFromTunnel = "tunnel"
