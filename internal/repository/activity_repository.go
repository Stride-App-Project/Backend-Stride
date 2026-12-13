package repository

import (
	"time"

	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

type ActivityRepository struct {
	db *gorm.DB
}

func NewActivityRepository(db *gorm.DB) *ActivityRepository {
	return &ActivityRepository{db: db}
}

func (r *ActivityRepository) Create(a *model.Activity) error {
	return r.db.Create(a).Error
}

// Riwayat milik satu user (semua visibilitas), terbaru dulu. Kolom route tidak diambil supaya ringan.
func (r *ActivityRepository) ListByUser(userID uint, limit, offset int) ([]model.Activity, error) {
	var items []model.Activity
	err := r.db.
		Omit("route").
		Where("user_id = ?", userID).
		Order("started_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, err
}

// Aktivitas milik ownerID yang visibilitasnya termasuk daftar visibilities.
func (r *ActivityRepository) ListVisibleByUser(ownerID uint, visibilities []string, limit, offset int) ([]model.Activity, error) {
	var items []model.Activity
	err := r.db.
		Omit("route").
		Where("user_id = ? AND visibility IN ?", ownerID, visibilities).
		Order("started_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, err
}

// Feed: aktivitas milik sendiri, ditambah aktivitas orang yang diikuti
// yang visibilitasnya public atau followers. Aktivitas private orang lain tidak ikut.
func (r *ActivityRepository) FeedForUser(userID uint, limit, offset int) ([]model.Activity, error) {
	var items []model.Activity
	err := r.db.
		Omit("route").
		Where(
			"(user_id IN (SELECT followee_id FROM follows WHERE follower_id = ?) AND visibility IN ?) OR user_id = ?",
			userID, []string{model.VisibilityPublic, model.VisibilityFollowers}, userID,
		).
		Order("started_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, err
}

// Tanpa pengecekan pemilik. Pengecekan siapa yang boleh melihat dilakukan di service.
func (r *ActivityRepository) FindByID(id uint) (*model.Activity, error) {
	var a model.Activity
	if err := r.db.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// Detail satu aktivitas, hanya kalau milik user tersebut.
func (r *ActivityRepository) FindByIDAndUser(id, userID uint) (*model.Activity, error) {
	var a model.Activity
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// Judul banyak aktivitas sekaligus (satu query), dipakai untuk teks notifikasi.
func (r *ActivityRepository) TitlesByIDs(ids []uint) (map[uint]string, error) {
	result := make(map[uint]string, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	var rows []struct {
		ID    uint
		Title string
	}
	err := r.db.Model(&model.Activity{}).
		Select("id, title").
		Where("id IN ?", ids).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row.Title
	}
	return result, nil
}

// Hanya kolom yang boleh diedit yang ditulis. Select dipakai supaya nilai kosong tetap tersimpan
// dan kolom lain (misalnya route) tidak ditulis ulang.
func (r *ActivityRepository) UpdateEditable(a *model.Activity) error {
	return r.db.Model(a).Select("Title", "Type", "Visibility").Updates(a).Error
}

// Menghapus aktivitas milik user beserta suka, komentar, dan notifikasinya, dalam satu transaksi.
// Mengembalikan jumlah aktivitas yang terhapus (0 berarti tidak ada atau bukan milik user).
func (r *ActivityRepository) DeleteByIDAndUser(id, userID uint) (int64, error) {
	var affected int64
	err := r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Activity{})
		if res.Error != nil {
			return res.Error
		}
		affected = res.RowsAffected
		if affected == 0 {
			return nil
		}
		if err := tx.Where("activity_id = ?", id).Delete(&model.Like{}).Error; err != nil {
			return err
		}
		if err := tx.Where("activity_id = ?", id).Delete(&model.Comment{}).Error; err != nil {
			return err
		}
		return tx.Where("activity_id = ?", id).Delete(&model.Notification{}).Error
	})
	return affected, err
}

// Hasil penjumlahan semua aktivitas satu user.
type ActivityTotals struct {
	TotalDistanceM  float64
	TotalDurationS  int64
	TotalActivities int64
}

// COALESCE membuat hasilnya 0 (bukan NULL) kalau user belum punya aktivitas.
func (r *ActivityRepository) TotalsByUser(userID uint) (ActivityTotals, error) {
	var t ActivityTotals
	err := r.db.Model(&model.Activity{}).
		Select("COALESCE(SUM(distance_m), 0) AS total_distance_m, COALESCE(SUM(duration_s), 0) AS total_duration_s, COUNT(*) AS total_activities").
		Where("user_id = ?", userID).
		Scan(&t).Error
	return t, err
}

// Total per hari dan per jenis aktivitas. Nama field dicocokkan dengan nama kolom hasil query.
// Dikelompokkan per jenis supaya kalori bisa dihitung dengan faktor yang berbeda tiap jenis.
type DailyTotal struct {
	Day           string
	Type          string
	DistanceM     float64
	DurationS     int64
	ActivityCount int64
}

// DailyTotals mengelompokkan aktivitas per hari dan jenis dalam rentang [from, to).
// Hari ditentukan menurut zona waktu tz (misalnya Asia/Jakarta), bukan UTC,
// supaya lari jam 05.30 WIB tidak masuk ke hari sebelumnya.
func (r *ActivityRepository) DailyTotals(userID uint, from, to time.Time, tz string) ([]DailyTotal, error) {
	var rows []DailyTotal
	err := r.db.Raw(`
		SELECT TO_CHAR(started_at AT TIME ZONE CAST(? AS text), 'YYYY-MM-DD') AS day,
		       type                         AS type,
		       COALESCE(SUM(distance_m), 0) AS distance_m,
		       COALESCE(SUM(duration_s), 0) AS duration_s,
		       COUNT(*)                     AS activity_count
		FROM activities
		WHERE user_id = ? AND started_at >= ? AND started_at < ?
		GROUP BY day, type
		ORDER BY day, type`, tz, userID, from, to).Scan(&rows).Error
	return rows, err
}
