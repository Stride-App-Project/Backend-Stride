package dto

import "time"

type PostImageResponse struct {
	URL    string `json:"url"` // alamat relatif, contoh /media/abc123.jpg (awali dengan alamat server)
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type PostResponse struct {
	ID           uint                `json:"id"`
	Caption      string              `json:"caption"`
	Visibility   string              `json:"visibility"`
	CreatedAt    time.Time           `json:"created_at"`
	Images       []PostImageResponse `json:"images"`
	User         ActivityOwner       `json:"user"`
	LikeCount    int64               `json:"like_count"`
	CommentCount int64               `json:"comment_count"`
	LikedByMe    bool                `json:"liked_by_me"`
}

type PostCommentResponse struct {
	ID        uint          `json:"id"`
	PostID    uint          `json:"post_id"`
	Content   string        `json:"content"`
	CreatedAt time.Time     `json:"created_at"`
	User      ActivityOwner `json:"user"`
}
