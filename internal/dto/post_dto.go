package dto

import "time"

type PostImageResponse struct {
	URL    string `json:"url"` // alamat relatif, contoh /media/abc123.jpg (awali dengan alamat server)
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type PostResponse struct {
	ID         uint                `json:"id"`
	Caption    string              `json:"caption"`
	Visibility string              `json:"visibility"`
	CreatedAt  time.Time           `json:"created_at"`
	Images     []PostImageResponse `json:"images"`
	User       ActivityOwner       `json:"user"`
}
