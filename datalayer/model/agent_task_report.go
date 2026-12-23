package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AgentTaskReport 探针上报的服务脚本运行状态（原 minion_task）。
type AgentTaskReport struct {
	ID         bson.ObjectID    `bson:"_id,omitempty"        json:"id"`
	TargetID   bson.ObjectID    `bson:"target_id"            json:"target_id"`
	TargetIDV1 int64            `bson:"target_idv1"          json:"target_idv1"`
	ScriptID   bson.ObjectID    `bson:"script_id,omitempty"  json:"script_id,omitzero"`
	Name       string           `bson:"name"                 json:"name"`
	Private    bool             `bson:"private"              json:"private"`
	Runtime    AgentTaskRuntime `bson:"runtime"              json:"runtime"`
	CreatedAt  time.Time        `bson:"created_at,omitempty" json:"created_at"`
}

func (AgentTaskReport) CollectionInfo() (string, string) {
	return "agent_task_report", "探针脚本运行状态"
}

type AgentTaskRuntime struct {
	State   string      `bson:"state"            json:"state"`
	Hash    string      `bson:"hash"             json:"hash"`
	From    string      `bson:"from"             json:"from"`
	Link    string      `bson:"link,omitempty"   json:"link,omitempty"`
	Cause   string      `bson:"cause,omitempty"  json:"cause,omitempty"`
	Failed  bool        `bson:"failed"           json:"failed"`
	Uptime  time.Time   `bson:"uptime,omitempty" json:"uptime,omitzero"`
	Runners TaskRunners `bson:"runners,omitempty" json:"runners,omitempty"`
}

type TaskRunner struct {
	Name     string         `bson:"name"              json:"name"`   // 内部服务名字
	Type     string         `bson:"type"              json:"type"`   // 类型
	Status   string         `bson:"status"            json:"status"` // 状态
	CodeVM   string         `bson:"code_vm"           json:"code_vm"`
	Private  bool           `bson:"private"           json:"private"`
	Cause    string         `bson:"cause,omitempty"   json:"cause,omitempty"`
	Metadata map[string]any `bson:"metadata,omitempty" json:"metadata,omitempty"`
	UseBy    []string       `bson:"use_by,omitempty"  json:"use_by,omitempty"`
}

type TaskRunners []*TaskRunner
