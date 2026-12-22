package service

import (
	"log"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
)

const previewMaxRunes = 100

// NotificationService membuat dan membaca notifikasi di dalam aplikasi.
type NotificationService struct {
	repo       *repository.NotificationRepository
	users      *repository.UserRepository
	activities *repository.ActivityRepository
	posts      *repository.PostRepository
}

func NewNotificationService(
	repo *repository.NotificationRepository,
	users *repository.UserRepository,
	activities *repository.ActivityRepository,
	posts *repository.PostRepository,
) *NotificationService {
	return &NotificationService{repo: repo, users: users, activities: activities, posts: posts}
}

// Notify membuat notifikasi untuk recipientID. Kegagalan hanya dicatat di log,
// supaya aksi utama (suka, komentar, ikuti) tidak ikut gagal gara-gara notifikasi.
// activityID 0 = tidak terkait aktivitas (notifikasi follow).
func (s *NotificationService) Notify(recipientID, actorID uint, typ string, activityID uint, preview string) {
	if recipientID == actorID {
		return // tidak perlu memberi tahu diri sendiri
	}

	// follow dan like hanya boleh satu per pasangan (komentar boleh banyak)
	if typ != model.NotifComment {
		exists, err := s.repo.Exists(recipientID, actorID, typ, activityID)
		if err != nil {
			log.Println("cek notifikasi gagal:", err)
			return
		}
		if exists {
			return
		}
	}

	n := &model.Notification{
		UserID:  recipientID,
		ActorID: actorID,
		Type:    typ,
		Preview: truncate(preview, previewMaxRunes),
	}
	if activityID != 0 {
		id := activityID
		n.ActivityID = &id
	}

	if err := s.repo.Create(n); err != nil {
		log.Println("buat notifikasi gagal:", err)
	}
}

// NotifyPost sama seperti Notify, tetapi untuk aksi pada sebuah post foto.
func (s *NotificationService) NotifyPost(recipientID, actorID uint, typ string, postID uint, preview string) {
	if recipientID == actorID {
		return
	}

	if typ != model.NotifComment {
		exists, err := s.repo.ExistsPost(recipientID, actorID, typ, postID)
		if err != nil {
			log.Println("cek notifikasi post gagal:", err)
			return
		}
		if exists {
			return
		}
	}

	id := postID
	n := &model.Notification{
		UserID:  recipientID,
		ActorID: actorID,
		Type:    typ,
		PostID:  &id,
		Preview: truncate(preview, previewMaxRunes),
	}
	if err := s.repo.Create(n); err != nil {
		log.Println("buat notifikasi post gagal:", err)
	}
}

// Retract menarik notifikasi saat aksinya dibatalkan (batal suka, berhenti mengikuti).
func (s *NotificationService) Retract(recipientID, actorID uint, typ string, activityID uint) {
	if err := s.repo.Delete(recipientID, actorID, typ, activityID); err != nil {
		log.Println("tarik notifikasi gagal:", err)
	}
}

// RetractPost menarik notifikasi post saat aksinya dibatalkan.
func (s *NotificationService) RetractPost(recipientID, actorID uint, typ string, postID uint) {
	if err := s.repo.DeletePost(recipientID, actorID, typ, postID); err != nil {
		log.Println("tarik notifikasi post gagal:", err)
	}
}

// List mengembalikan notifikasi milik user, lengkap dengan data pelaku,
// judul aktivitas, dan gambar pertama post.
func (s *NotificationService) List(userID uint, unreadOnly bool, page, limit int) ([]dto.NotificationResponse, error) {
	items, err := s.repo.List(userID, unreadOnly, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}

	actorSeen := make(map[uint]bool)
	actorIDs := make([]uint, 0, len(items))
	activitySeen := make(map[uint]bool)
	activityIDs := make([]uint, 0, len(items))
	postSeen := make(map[uint]bool)
	postIDs := make([]uint, 0, len(items))
	for _, n := range items {
		if !actorSeen[n.ActorID] {
			actorSeen[n.ActorID] = true
			actorIDs = append(actorIDs, n.ActorID)
		}
		if n.ActivityID != nil && !activitySeen[*n.ActivityID] {
			activitySeen[*n.ActivityID] = true
			activityIDs = append(activityIDs, *n.ActivityID)
		}
		if n.PostID != nil && !postSeen[*n.PostID] {
			postSeen[*n.PostID] = true
			postIDs = append(postIDs, *n.PostID)
		}
	}

	actors, err := s.users.FindByIDs(actorIDs)
	if err != nil {
		return nil, err
	}
	actorByID := make(map[uint]model.User, len(actors))
	for _, a := range actors {
		actorByID[a.ID] = a
	}

	titles, err := s.activities.TitlesByIDs(activityIDs)
	if err != nil {
		return nil, err
	}
	firstImages, err := s.posts.FirstImageNames(postIDs)
	if err != nil {
		return nil, err
	}

	result := make([]dto.NotificationResponse, 0, len(items))
	for _, n := range items {
		actor := actorByID[n.ActorID]
		res := dto.NotificationResponse{
			ID:   n.ID,
			Type: n.Type,
			Actor: dto.ActivityOwner{
				ID:       actor.ID,
				Name:     actor.Name,
				PhotoURL: actor.PhotoURL,
			},
			ActivityID: n.ActivityID,
			PostID:     n.PostID,
			Preview:    n.Preview,
			IsRead:     n.ReadAt != nil,
			CreatedAt:  n.CreatedAt.UTC(),
		}
		if n.ActivityID != nil {
			res.ActivityTitle = titles[*n.ActivityID]
		}
		if n.PostID != nil {
			if name := firstImages[*n.PostID]; name != "" {
				res.PostImageURL = imageURLPrefix + name
			}
		}
		result = append(result, res)
	}
	return result, nil
}

func (s *NotificationService) UnreadCount(userID uint) (int64, error) {
	return s.repo.CountUnread(userID)
}

// MarkRead menandai notifikasi tertentu sudah dibaca. Daftar ids kosong = tandai semuanya.
// Mengembalikan jumlah notifikasi yang masih belum dibaca.
func (s *NotificationService) MarkRead(userID uint, ids []uint) (int64, error) {
	var err error
	if len(ids) == 0 {
		err = s.repo.MarkAllRead(userID)
	} else {
		err = s.repo.MarkRead(userID, ids)
	}
	if err != nil {
		return 0, err
	}
	return s.repo.CountUnread(userID)
}

// truncate memotong teks sampai n karakter (bukan byte), supaya huruf non-Latin dan emoji tidak terpotong separuh.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
