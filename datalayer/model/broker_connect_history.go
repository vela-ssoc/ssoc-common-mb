package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type BrokerConnectHistory struct {
	ID             bson.ObjectID `bson:"_id,omitempty"   json:"id"`
	TargetID       bson.ObjectID `bson:"target_id"       json:"target_id"`
	TargetIDV1     int64         `bson:"target_idv1"     json:"target_idv1"`
	Ident          string        `bson:"ident"            json:"ident"`
	ExecuteStat    ExecuteStat   `bson:"execute_stat"    json:"execute_stat,omitzero"`
	TunnelStat     TunnelStat    `bson:"tunnel_stat"     json:"tunnel_stat"`
	Seconds        int64         `bson:"seconds"         json:"seconds"`
	DisconnectedAt time.Time     `bson:"disconnected_at" json:"disconnected_at"`
}

func (BrokerConnectHistory) CollectionInfo() (string, string) {
	return "broker_connect_history", "中继节点连接历史记录"
}
