package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type AIChatModel struct {
	ID          bson.ObjectID      `bson:"_id,omitempty"        json:"id"`
	Enabled     bool               `bson:"enabled"              json:"enabled"`
	BaseURL     string             `bson:"base_url"             json:"base_url"`
	APIKey      string             `bson:"api_key"              json:"api_key"`
	MaxStep     int                `bson:"max_step"             json:"max_step"`
	Models      AIChatModelEntries `bson:"models"               json:"models"`      // 允许使用的模型
	Instruction string             `bson:"instruction"          json:"instruction"` // 默认系统提示词
	CreatedAt   time.Time          `bson:"created_at,omitempty" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at,omitempty" json:"updated_at"`
}

func (AIChatModel) CollectionInfo() (string, string) { return "ai_chat_model", "AI 对话模型配置" }

func (m AIChatModel) IfMaxStep(fallback int) int {
	if m.MaxStep > 0 {
		return m.MaxStep
	}

	return fallback
}

type AIChatModelEntries []AIChatModelEntry

func (es AIChatModelEntries) Lookup(modelName string) (AIChatModelEntry, bool) {
	for _, e := range es {
		if modelName == e.Name {
			return e, true
		}
	}

	return AIChatModelEntry{}, false
}

type AIChatModelEntry struct {
	Name        string             `bson:"name"             json:"name"        validate:"required"`
	Protocol    string             `bson:"protocol"         json:"protocol"    validate:"required,oneof=responses chat-completions"`
	Internal    bool               `bson:"internal"         json:"internal"` // 企业内部部署、内部网络访问、不经过公网传输的大模型。
	Description string             `bson:"description"      json:"description" validate:"lte=5000"`
	Family      string             `bson:"family,omitempty" json:"family,omitempty"`
	ToolCall    bool               `bson:"tool_call"        json:"tool_call"`
	Modalities  *AIModelModalities `bson:"modalities"       json:"modalities"`
	Limit       *AIModelLimit      `bson:"limit"            json:"limit"`
	LastUpdated string             `bson:"last_updated"     json:"last_updated"`
	ReleaseDate string             `bson:"release_date"     json:"release_date"`
}

const (
	AIChatProtocolResponses       = "responses"
	AIChatProtocolChatCompletions = "chat-completions"
)
