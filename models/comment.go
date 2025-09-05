package models

import "time"

type Comment struct {
	ID        int       `json:"id"`
	ParentID  *int      `json:"parent_id"`
	Author    string    `json:"author"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
	Children  []Comment `json:"children,omitempty"`
}

type CommentRequest struct {
	ParentID *int   `json:"parent_id"`
	Author   string `json:"author" binding:"required"`
	Text     string `json:"text" binding:"required"`
}
