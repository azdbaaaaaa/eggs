package model

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// AspectRatio represents supported video aspect ratios.
type AspectRatio string

const (
	AspectRatio9x16 AspectRatio = "9:16"
	AspectRatio16x9 AspectRatio = "16:9"
	AspectRatio1x1  AspectRatio = "1:1"
)

// PromptModel represents supported text models used for prompts.
type PromptModel string

const (
	PromptModelKimi PromptModel = "kimi"
)

// VideoModel represents supported video generation models.
type VideoModel string

const (
	VideoModelSeeDance VideoModel = "seedance"
	VideoModelKLingAI  VideoModel = "klingai"
)

// BasePromptTemplate 可选基础字段，后续可扩展公共属性。
type BasePromptTemplate struct {
	Summary string `bson:"summary,omitempty" json:"summary,omitempty"` // 可选的简要说明
}

// ScenePromptTemplate 场景提示词模板配置
// 对应 PRD 6.2.7 场景弹窗相关字段
type ScenePromptTemplate struct {
	BasePromptTemplate `bson:",inline"`

	UseSceneIndex  bool `bson:"use_scene_index" json:"use_scene_index"`   // 是否包含场景序号
	UsePlotSummary bool `bson:"use_plot_summary" json:"use_plot_summary"` // 是否包含剧情梗概
	UsePlotContent bool `bson:"use_plot_content" json:"use_plot_content"` // 是否包含剧情内容
	UseCharacters  bool `bson:"use_characters" json:"use_characters"`     // 是否包含出场人物
}

// CharacterPromptTemplate 人物提示词模板配置
type CharacterPromptTemplate struct {
	BasePromptTemplate `bson:",inline"`

	UsePlotSummary bool `bson:"use_plot_summary" json:"use_plot_summary"`
	UsePlotContent bool `bson:"use_plot_content" json:"use_plot_content"`
	UseCharacters  bool `bson:"use_characters" json:"use_characters"` // 出场人物
	UseActions     bool `bson:"use_actions" json:"use_actions"`       // 人物动作事件
	UseEmotion     bool `bson:"use_emotion" json:"use_emotion"`       // 角色状态/表情
}

// PropPromptTemplate 道具提示词模板配置
type PropPromptTemplate struct {
	BasePromptTemplate `bson:",inline"`

	UsePlotSummary bool `bson:"use_plot_summary" json:"use_plot_summary"`
	UsePlotContent bool `bson:"use_plot_content" json:"use_plot_content"`
	UsePropDesc    bool `bson:"use_prop_desc" json:"use_prop_desc"`   // 道具描述
	UsePropUsage   bool `bson:"use_prop_usage" json:"use_prop_usage"` // 道具使用场景
}

// StoryboardPromptTemplate 分镜提示词模板配置
type StoryboardPromptTemplate struct {
	BasePromptTemplate `bson:",inline"`

	UsePlotSummary  bool `bson:"use_plot_summary" json:"use_plot_summary"`
	UsePlotContent  bool `bson:"use_plot_content" json:"use_plot_content"`
	UseCharacters   bool `bson:"use_characters" json:"use_characters"`
	UseActions      bool `bson:"use_actions" json:"use_actions"`
	UseEmotion      bool `bson:"use_emotion" json:"use_emotion"`
	UseCameraMove   bool `bson:"use_camera_move" json:"use_camera_move"`     // 镜头运动
	UseComposition  bool `bson:"use_composition" json:"use_composition"`     // 画面构图
	UseDialogue     bool `bson:"use_dialogue" json:"use_dialogue"`           // 台词
	UseActionStatus bool `bson:"use_action_status" json:"use_action_status"` // 动作状态
}

// ProjectSetting represents per-project configuration.
// MongoDB collection: project_settings
type ProjectSetting struct {
	Base `bson:",inline"`

	ProjectID string      `bson:"project_id" json:"project_id"` // references Project.ID
	Aspect    AspectRatio `bson:"aspect_ratio" json:"aspect_ratio"`

	AssetPromptModel      PromptModel  `bson:"asset_prompt_model" json:"asset_prompt_model"`
	StoryboardPromptModel PromptModel  `bson:"storyboard_prompt_model" json:"storyboard_prompt_model"`
	VideoModels           []VideoModel `bson:"video_models" json:"video_models"`

	ScenePromptTemplate      ScenePromptTemplate      `bson:"scene_prompt_template" json:"scene_prompt_template"`
	CharacterPromptTemplate  CharacterPromptTemplate  `bson:"character_prompt_template" json:"character_prompt_template"`
	PropPromptTemplate       PropPromptTemplate       `bson:"prop_prompt_template" json:"prop_prompt_template"`
	StoryboardPromptTemplate StoryboardPromptTemplate `bson:"storyboard_prompt_template" json:"storyboard_prompt_template"`
}

// Collection returns the MongoDB collection name for GlobalSetting.
func (ProjectSetting) Collection() string { return "project_settings" }

// EnsureIndexes creates indexes for the global_settings collection.
func (ProjectSetting) EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	coll := db.Collection((ProjectSetting{}).Collection())
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "project_id", Value: 1}},
			Options: options.Index().SetName("idx_project_id").SetUnique(true),
		},
	}
	_, err := coll.Indexes().CreateMany(ctx, indexes)
	return err
}
