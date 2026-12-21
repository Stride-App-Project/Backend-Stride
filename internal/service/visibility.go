package service

import (
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
)

// canViewByVisibility: apakah viewer boleh melihat sesuatu milik ownerID dengan visibilitas tertentu.
// Pemilik selalu boleh. Aturannya sama dengan aktivitas.
func canViewByVisibility(follows *repository.FollowRepository, viewerID, ownerID uint, visibility string) (bool, error) {
	if viewerID == ownerID {
		return true, nil
	}
	switch visibility {
	case model.VisibilityPublic:
		return true, nil
	case model.VisibilityFollowers:
		return follows.IsFollowing(viewerID, ownerID)
	default: // private
		return false, nil
	}
}

// visibilitiesFor: visibilitas apa saja milik ownerID yang boleh dilihat viewerID.
func visibilitiesFor(follows *repository.FollowRepository, viewerID, ownerID uint) ([]string, error) {
	if viewerID == ownerID {
		return []string{model.VisibilityPublic, model.VisibilityFollowers, model.VisibilityPrivate}, nil
	}

	following, err := follows.IsFollowing(viewerID, ownerID)
	if err != nil {
		return nil, err
	}
	if following {
		return []string{model.VisibilityPublic, model.VisibilityFollowers}, nil
	}
	return []string{model.VisibilityPublic}, nil
}
