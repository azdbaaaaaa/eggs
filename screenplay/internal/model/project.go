package model

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ProjectStatus represents the lifecycle state of a project.
type ProjectStatus string

const (
	ProjectStatusDraft      ProjectStatus = "draft"
	ProjectStatusGenerating ProjectStatus = "generating"
	ProjectStatusCompleted  ProjectStatus = "completed"
	ProjectStatusFailed     ProjectStatus = "failed"
)

// Project represents a short-drama project.
// MongoDB collection: projects
type Project struct {
	Base        `bson:",inline"`
	OwnerID     string        `bson:"owner_id" json:"owner_id"`
	TeamID      string        `bson:"team_id" json:"team_id"`
	Name        string        `bson:"name" json:"name"`
	CoverURL    string        `bson:"cover_url,omitempty" json:"cover_url,omitempty"`
	CurrentStep int           `bson:"current_step" json:"current_step"` // 1-5
	Status      ProjectStatus `bson:"status" json:"status"`             // draft|generating|completed|failed
}

// Collection returns the MongoDB collection name for Project.
func (Project) Collection() string { return "projects" }

// EnsureIndexes creates indexes for the projects collection.
func (Project) EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	coll := db.Collection((Project{}).Collection())
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "owner_id", Value: 1}, {Key: "updated_at", Value: -1}},
			Options: options.Index().SetName("idx_owner_updated"),
		},
		{
			Keys:    bson.D{{Key: "team_id", Value: 1}, {Key: "updated_at", Value: -1}},
			Options: options.Index().SetName("idx_team_updated"),
		},
		{
			Keys:    bson.D{{Key: "team_id", Value: 1}, {Key: "status", Value: 1}},
			Options: options.Index().SetName("idx_team_status"),
		},
	}
	_, err := coll.Indexes().CreateMany(ctx, indexes)
	return err
}
