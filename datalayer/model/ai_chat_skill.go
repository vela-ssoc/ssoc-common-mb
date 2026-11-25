package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type AIChatSkill struct {
	ID          bson.ObjectID `bson:"_id,omitempty"        json:"id"`
	Enabled     bool          `bson:"enabled"              json:"enabled"`
	FrontMatter FrontMatter   `bson:"front_matter"         json:"front_matter"`
	Content     string        `bson:"content"              json:"content"`
	CreatedBy   Operator      `bson:"created_by"           json:"created_by"`
	UpdatedBy   Operator      `bson:"updated_by"           json:"updated_by"`
	CreatedAt   time.Time     `bson:"created_at,omitempty" json:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at,omitempty" json:"updated_at"`
}

func (AIChatSkill) CollectionInfo() (string, string) { return "ai_chat_skill", "AI 技能目录" }

type FrontMatter struct {
	Name        string `bson:"name"        json:"name"        yaml:"name"`
	Description string `bson:"description" json:"description" yaml:"description"`
}
