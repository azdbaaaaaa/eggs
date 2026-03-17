package model

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Screenplay represents screenplay content (current or historical version).
// MongoDB collection: screenplays
// - is_current=true: current active screenplay (one per project, unique)
// - is_current=false: historical versions (up to 20 per project)
type Screenplay struct {
	Base       `bson:",inline"`
	ProjectID  string `bson:"project_id" json:"project_id"`
	Content    string `bson:"content" json:"content"`               // 剧本文本（≤10000字）
	IsCurrent  bool   `bson:"is_current" json:"is_current"`         // true=当前稿, false=历史版本
	VersionNum int    `bson:"version_number" json:"version_number"` // 版本号，当前稿 version_num 最大，历史版本从 1 开始递增
}

// Collection returns the MongoDB collection name for Screenplay.
func (Screenplay) Collection() string { return "screenplays" }

// EnsureIndexes creates indexes for the screenplays collection.
func (Screenplay) EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	coll := db.Collection((Screenplay{}).Collection())
	indexes := []mongo.IndexModel{
		{
			// 保证每项目只有一个当前稿（is_current=true）
			Keys:    bson.D{{Key: "project_id", Value: 1}, {Key: "is_current", Value: 1}},
			Options: options.Index().SetName("idx_project_current").SetUnique(true).SetPartialFilterExpression(bson.M{"is_current": true}),
		},
		{
			// 查询历史版本列表（按版本号倒序）
			Keys:    bson.D{{Key: "project_id", Value: 1}, {Key: "version_number", Value: -1}},
			Options: options.Index().SetName("idx_project_version"),
		},
	}
	_, err := coll.Indexes().CreateMany(ctx, indexes)
	return err
}
