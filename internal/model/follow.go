package model

import "time"

// Follow = satu baris di tabel "follows": FollowerID mengikuti FolloweeID.
// Pasangan (follower, followee) unik, jadi tidak bisa mengikuti orang yang sama dua kali.
type Follow struct {
	ID         uint `gorm:"primaryKey"`
	FollowerID uint `gorm:"not null;uniqueIndex:idx_follow_pair"`
	FolloweeID uint `gorm:"not null;uniqueIndex:idx_follow_pair;index"`
	CreatedAt  time.Time
}
