package dto

import "time"

// Status suka setelah like/unlike.
type LikeState struct {
	Liked     bool  `json:"liked"`
	LikeCount int64 `json:"like_count"`
}

type CreateCommentRequest struct {
	Content string `json:"content" binding:"required,max=500"`
}

type CommentResponse struct {
	ID         uint          `json:"id"`
	ActivityID uint          `json:"activity_id"`
	Content    string        `json:"content"`
	CreatedAt  time.Time     `json:"created_at"`
	User       ActivityOwner `json:"user"`
}
