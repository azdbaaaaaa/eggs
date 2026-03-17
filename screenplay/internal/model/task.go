package model

// GenerationTask represents async generation jobs (full pipeline or partial).
// MongoDB collection: generation_tasks
type GenerationTask struct {
	Base      `bson:",inline"`
	ProjectID string `bson:"project_id" json:"project_id"`
	Type      string `bson:"type" json:"type"`     // full_pipeline|scene|character|prop|storyboard|video
	Status    string `bson:"status" json:"status"` // queued|running|completed|failed|cancelled
	Progress  int    `bson:"progress" json:"progress"`
	Error     string `bson:"error,omitempty" json:"error,omitempty"`
}

