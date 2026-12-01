package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ServiceScript struct {
	ID        bson.ObjectID `bson:"_id,omitempty"        json:"id"`
	IDV1      int64         `bson:"idv1"                 json:"idv1"`
	Revision  int64         `bson:"revision"             json:"revision"`
	Content   string        `bson:"content"              json:"content"`
	Checksum  Checksum      `bson:"checksum"             json:"checksum"`
	CreatedBy Operator      `bson:"created_by"           json:"created_by"`
	UpdatedBy Operator      `bson:"updated_by"           json:"updated_by"`
	CreatedAt time.Time     `bson:"created_at,omitempty" json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at,omitempty" json:"updated_at"`
}

func (ServiceScript) CollectionInfo() (string, string) {
	return "service_script", "服务脚本"
}
