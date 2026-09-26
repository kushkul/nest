package models

import "time"

type Thread struct {
	ID           int64     `json:"id"`
	XID          string    `json:"x_id,omitempty"`
	AuthorName   string    `json:"author_name"`
	AuthorHandle string    `json:"author_handle"`
	URL          string    `json:"url"`
	Title        string    `json:"title"`
	Content      string    `json:"content,omitempty"`
	Summary      string    `json:"summary,omitempty"`
	Category     string    `json:"category,omitempty"`
	Saved        bool      `json:"saved"`
	Status       string    `json:"status"`
	LikesCount   int       `json:"likes_count"`
	CommentsCount int      `json:"comments_count"`
	ViewsCount   int       `json:"views_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
