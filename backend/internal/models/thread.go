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
	Attachments   []PostAttachment `json:"attachments,omitempty"`
	Images        []ThreadImage    `json:"images,omitempty"`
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

type PostAttachment struct {
	Kind string `json:"kind"`
	URL  string `json:"url,omitempty"`
	Text string `json:"text,omitempty"`
}

type ThreadImage struct {
	Position int    `json:"position"`
	AltText  string `json:"alt_text,omitempty"`
}

type ImportedImage struct {
	ImageFile
	Data []byte
}

type ImageFile struct {
	ThreadImage
	MediaKey    string
	ContentType string
	Path        string
}
