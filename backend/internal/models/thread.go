package models

import "time"

type Thread struct {
	ID            int64            `json:"id"`
	XID           string           `json:"x_id,omitempty"`
	AuthorName    string           `json:"author_name"`
	AuthorHandle  string           `json:"author_handle"`
	URL           string           `json:"url"`
	Platform      string           `json:"platform"`
	Kind          string           `json:"kind"`
	Title         string           `json:"title"`
	Content       string           `json:"content,omitempty"`
	Summary       string           `json:"summary,omitempty"`
	Tags          []string         `json:"tags"`
	Saved         bool             `json:"saved"`
	Status        string           `json:"status"`
	LikesCount    int64            `json:"likes_count"`
	CommentsCount int64            `json:"comments_count"`
	ViewsCount    int64            `json:"views_count"`
	PublicMetrics map[string]int64 `json:"public_metrics,omitempty"`
	PublishedAt   *time.Time       `json:"published_at,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}
