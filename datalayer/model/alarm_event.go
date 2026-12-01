package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type AlarmEvent struct {
	ID          bson.ObjectID     `bson:"_id,omitempty"        json:"id"`
	Title       string            `bson:"title"                json:"title"`
	Labels      map[string]string `bson:"labels"               json:"labels"`
	Annotations map[string]string `bson:"annotations"          json:"annotations"`
	Values      map[string]any    `bson:"values"               json:"values"`
	Fingerprint string            `bson:"fingerprint"          json:"fingerprint"`
	CreatedAt   time.Time         `bson:"created_at,omitempty" json:"created_at"`
	UpdatedAt   time.Time         `bson:"updated_at,omitempty" json:"updated_at"`
}

func (AlarmEvent) CollectionInfo() (string, string) { return "alarm_event", "告警事件" }
