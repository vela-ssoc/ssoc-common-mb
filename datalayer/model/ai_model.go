package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AIModel 模型信息来自：https://models.dev/models.json
type AIModel struct {
	DBID             bson.ObjectID      `json:"-"                           bson:"_id,omitempty"`
	ID               string             `json:"id"                          bson:"id"`
	Organization     string             `json:"organization"                bson:"organization"`
	ModelName        string             `json:"model_name"                  bson:"model_name"`
	Name             string             `json:"name"                        bson:"name"`
	Description      string             `json:"description"                 bson:"description"`
	Family           string             `json:"family,omitempty"            bson:"family,omitempty"`
	Attachment       bool               `json:"attachment"                  bson:"attachment"`
	Reasoning        bool               `json:"reasoning"                   bson:"reasoning"`
	ToolCall         bool               `json:"tool_call"                   bson:"tool_call"`
	StructuredOutput bool               `json:"structured_output,omitempty" bson:"structured_output,omitempty"`
	Temperature      bool               `json:"temperature,omitempty"       bson:"temperature,omitempty"`
	Knowledge        string             `json:"knowledge,omitempty"         bson:"knowledge,omitempty"`
	ReleaseDate      string             `json:"release_date"                bson:"release_date"`
	LastUpdated      string             `json:"last_updated"                bson:"last_updated"`
	Modalities       AIModelModalities  `json:"modalities"                  bson:"modalities"`
	OpenWeights      bool               `json:"open_weights"                bson:"open_weights"`
	Limit            AIModelLimit       `json:"limit"                       bson:"limit"`
	License          string             `json:"license,omitempty"           bson:"license,omitempty"`
	Links            []AIModelLink      `json:"links,omitempty"             bson:"links,omitempty"`
	Weights          []AIModelWeight    `json:"weights,omitempty"           bson:"weights,omitempty"`
	Benchmarks       []AIModelBenchmark `json:"benchmarks,omitempty"        bson:"benchmarks,omitempty"`
	CreatedAt        time.Time          `json:"created_at,omitzero"         bson:"created_at,omitempty"`
	UpdatedAt        time.Time          `json:"updated_at,omitzero"         bson:"updated_at,omitempty"`
}

func (AIModel) CollectionInfo() (string, string) {
	return "ai_model", "大模型信息"
}

type AIModelModalities struct {
	Input  []string `json:"input"  bson:"input"`
	Output []string `json:"output" bson:"output"`
}

type AIModelLimit struct {
	Context int64 `json:"context"         bson:"context"`
	Input   int64 `json:"input,omitempty" bson:"input,omitempty"`
	Output  int64 `json:"output"          bson:"output"`
}

type AIModelLink struct {
	Label string `json:"label"          bson:"label"`
	URL   string `json:"url"            bson:"url"`
	Type  string `json:"type,omitempty" bson:"type,omitempty"`
}

type AIModelWeight struct {
	Label  string `json:"label"            bson:"label"`
	URL    string `json:"url"              bson:"url"`
	Format string `json:"format,omitempty" bson:"format,omitempty"`
}

type AIModelBenchmark struct {
	Name   string  `json:"name"   bson:"name"`
	Score  float64 `json:"score"  bson:"score"`
	Metric string  `json:"metric" bson:"metric"`
	Source string  `json:"source" bson:"source"`
}
