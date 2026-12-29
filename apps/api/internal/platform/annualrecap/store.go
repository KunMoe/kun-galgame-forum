package annualrecap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	mathrand "math/rand/v2"
	"slices"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	msgModel "kun-galgame-api/internal/platform/message/model"
	msgRepo "kun-galgame-api/internal/platform/message/repository"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Recap struct {
	UserID       int             `gorm:"column:user_id;primaryKey"`
	Year         int             `gorm:"column:year;primaryKey"`
	Data         json.RawMessage `gorm:"column:data;type:jsonb"`
	GalgameIndex int             `gorm:"column:galgame_index"`
	IsPublic     bool            `gorm:"column:is_public"`
	ViewedAt     *time.Time      `gorm:"column:viewed_at"`
	DrawPoints   *int            `gorm:"column:draw_points"`
	DrawnAt      *time.Time      `gorm:"column:drawn_at"`
	Feedback     *string         `gorm:"column:feedback"`
	FeedbackAt   *time.Time      `gorm:"column:feedback_at"`
	CreatedAt    time.Time       `gorm:"column:created_at"`
	UpdatedAt    time.Time       `gorm:"column:updated_at"`
}

func (Recap) TableName() string { return "annual_recap" }

func (r Recap) Snapshot() (Snapshot, error) {
	var s Snapshot
	err := json.Unmarshal(r.Data, &s)
	return s, err
}

type Topic struct {
	ID         int
	Title      string
	LikeCount  int
	ReplyCount int
}

type Store struct{ db *gorm.DB }

func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

func (s *Store) List(ctx context.Context, userID int) ([]Recap, error) {
	var rows []Recap
	err := s.db.WithContext(ctx).Select("user_id, year, is_public, viewed_at").
		Where("user_id = ?", userID).Order("year DESC").Find(&rows).Error
	return rows, err
}

func (s *Store) Get(ctx context.Context, userID, year int) (*Recap, error) {
	return s.one(s.db.WithContext(ctx).Where("user_id = ? AND year = ?", userID, year))
}

// Public is the newest recap the user has published.
func (s *Store) Public(ctx context.Context, userID int) (*Recap, error) {
	return s.one(s.db.WithContext(ctx).Where("user_id = ? AND is_public", userID).Order("year DESC"))
}

func (s *Store) one(q *gorm.DB) (*Recap, error) {
	var row Recap
	if err := q.Take(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Store) SetPublic(ctx context.Context, userID, year int, public bool) error {
	return s.db.WithContext(ctx).Model(&Recap{}).Where("user_id = ? AND year = ?", userID, year).
		Updates(map[string]any{"is_public": public, "updated_at": time.Now()}).Error
}

// Topic returns the author's topic while it is still up. forPublic also leaves
// out one that an anonymous reader could not open, or that is NSFW.
func (s *Store) Topic(ctx context.Context, id, authorID int, forPublic bool) (*Topic, error) {
	q := s.db.WithContext(ctx).Table("topic").Select("id, title, like_count, reply_count").
		Where("id = ? AND user_id = ? AND status <> 1", id, authorID)
	if forPublic {
		q = q.Where("access_scope = 'public' AND NOT is_nsfw")
	}
	var row Topic
	if err := q.Take(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &row, nil
}

// UnviewedYear is the newest year whose recap the user has not opened, or nil.
func (s *Store) UnviewedYear(ctx context.Context, userID int) (*int, error) {
	var years []int
	err := s.db.WithContext(ctx).Model(&Recap{}).Where("user_id = ? AND viewed_at IS NULL", userID).
		Order("year DESC").Limit(1).Pluck("year", &years).Error
	if err != nil || len(years) == 0 {
		return nil, err
	}
	return &years[0], nil
}

func (s *Store) MarkViewed(ctx context.Context, userID, year int) error {
	return s.db.WithContext(ctx).Model(&Recap{}).
		Where("user_id = ? AND year = ? AND viewed_at IS NULL", userID, year).
		Update("viewed_at", time.Now()).Error
}

// SetFeedback replaces the user's message; an empty one takes it back.
func (s *Store) SetFeedback(ctx context.Context, userID, year int, text string) error {
	values := map[string]any{"feedback": nil, "feedback_at": nil}
	if text != "" {
		values = map[string]any{"feedback": text, "feedback_at": time.Now()}
	}
	return s.db.WithContext(ctx).Model(&Recap{}).Where("user_id = ? AND year = ?", userID, year).Updates(values).Error
}

func (s *Store) Site(ctx context.Context, year int) (*Site, error) {
	var row struct {
		Data      json.RawMessage
		UpdatedAt time.Time
	}
	if err := s.db.WithContext(ctx).Table("annual_recap_site").Where("year = ?", year).Take(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	site := Site{CountedAt: row.UpdatedAt}
	return &site, json.Unmarshal(row.Data, &site)
}

func (s *Store) SaveSite(ctx context.Context, year int, site Site) error {
	data, err := json.Marshal(site)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Exec(`INSERT INTO annual_recap_site (year, data) VALUES (?, ?)
		ON CONFLICT (year) DO UPDATE SET data = excluded.data, updated_at = now()`, year, json.RawMessage(data)).Error
}

type Ranked struct {
	UserID       int
	GalgameIndex int
	Persona      Persona
	Rank         int
}

// Ranking gives equal scores the same rank and lists them by user id.
func (s *Store) Ranking(ctx context.Context, year, offset, limit int) ([]Ranked, int, error) {
	var total int64
	if err := s.db.WithContext(ctx).Model(&Recap{}).Where("year = ?", year).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Ranked
	err := s.db.WithContext(ctx).Raw(`SELECT user_id, galgame_index, data->>'persona' AS persona,
			rank() OVER (ORDER BY galgame_index DESC) AS rank
		FROM annual_recap WHERE year = ? ORDER BY galgame_index DESC, user_id OFFSET ? LIMIT ?`, year, offset, limit).Scan(&rows).Error
	return rows, int(total), err
}

// RankOf counts who scored higher.
func (s *Store) RankOf(ctx context.Context, year, index int) (rank, total int, err error) {
	var row struct{ Above, Total int }
	err = s.db.WithContext(ctx).Raw(`SELECT count(*) FILTER (WHERE galgame_index > ?) AS above, count(*) AS total
		FROM annual_recap WHERE year = ?`, index, year).Scan(&row).Error
	return row.Above + 1, row.Total, err
}

type Published struct {
	UserID    int
	Year      int
	Persona   Persona
	UpdatedAt time.Time
}

// PublishedPage leaves out a recap its owner has never opened: recaps start
// published, and the list is what search engines are told about.
func (s *Store) PublishedPage(ctx context.Context, offset, limit int) ([]Published, int, error) {
	q := s.db.WithContext(ctx).Model(&Recap{}).Where("is_public AND viewed_at IS NOT NULL")
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Published
	err := q.Select("user_id, year, data->>'persona' AS persona, updated_at").
		Order("year DESC, user_id").Offset(offset).Limit(limit).Scan(&rows).Error
	return rows, int(total), err
}

type Usage struct {
	RecipientCount int
	ViewedCount    int
	PublicCount    int
	DrawnCount     int
	DrawnPoints    int
	FeedbackCount  int
}

func (s *Store) Usage(ctx context.Context, year int) (Usage, error) {
	var u Usage
	err := s.db.WithContext(ctx).Raw(`SELECT count(*) AS recipient_count, count(viewed_at) AS viewed_count,
			count(*) FILTER (WHERE is_public) AS public_count, count(drawn_at) AS drawn_count,
			coalesce(sum(draw_points) FILTER (WHERE drawn_at IS NOT NULL), 0) AS drawn_points, count(feedback) AS feedback_count
		FROM annual_recap WHERE year = ?`, year).Scan(&u).Error
	return u, err
}

func (s *Store) FeedbackPage(ctx context.Context, year, offset, limit int) ([]Recap, int, error) {
	q := s.db.WithContext(ctx).Model(&Recap{}).Where("year = ? AND feedback IS NOT NULL", year)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Recap
	err := q.Select("user_id, year, feedback, feedback_at").Order("feedback_at DESC, user_id").Offset(offset).Limit(limit).Find(&rows).Error
	return rows, int(total), err
}

// Save writes one recap per user. A new recap starts published, except for a
// user who shows their profile to signed-in users only; a recap that exists
// keeps what its owner chose.
func (s *Store) Save(ctx context.Context, year int, users []*Source) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var reserved []int
		if err := tx.Table("kungal_user_state").Where("is_profile_sign_in_required").
			Pluck("user_id", &reserved).Error; err != nil {
			return err
		}
		for _, u := range users {
			snap := u.Snapshot()
			data, err := json.Marshal(snap)
			if err != nil {
				return err
			}
			now := time.Now()
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "user_id"}, {Name: "year"}},
				DoUpdates: clause.Assignments(map[string]any{"data": json.RawMessage(data), "galgame_index": snap.GalgameIndex, "updated_at": now}),
			}).Create(&Recap{UserID: u.UserID, Year: year, Data: data, GalgameIndex: snap.GalgameIndex, IsPublic: !slices.Contains(reserved, u.UserID), CreatedAt: now, UpdatedAt: now}).Error; err != nil {
				return fmt.Errorf("user %d: %w", u.UserID, err)
			}
		}
		return nil
	})
}

// Short names out of the web's ANNUAL_RECAP_NAMES.
var names = []string{"杂鱼♡", "臭杂鱼♡", "笨萝莉", "小杂鱼♡"}

func noticeFor(year int) string {
	return fmt.Sprintf("喂，%s！%d 年终总结写好了。这一年干了什么，鲲全都知道哦？不敢看的话就算了♡",
		names[mathrand.IntN(len(names))], year)
}

// NoticeCount is how many users Notify has told about the year.
func (s *Store) NoticeCount(ctx context.Context, year int) (int, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&msgModel.Message{}).
		Where("subject_kind = 'annual_recap' AND subject_id = ?", year).Count(&n).Error
	return int(n), err
}

// Notify tells every user who has this year's recap, once: running it again
// skips the users already told.
func (s *Store) Notify(ctx context.Context, year int) (int, error) {
	var ids []int
	if err := s.db.WithContext(ctx).Model(&Recap{}).Where("year = ?", year).Order("user_id").
		Pluck("user_id", &ids).Error; err != nil {
		return 0, err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			if err := msgRepo.InsertOnce(ctx, database.ConnOf(tx), &msgModel.Message{
				ReceiverID: id,
				Type:       "notice",
				Status:     "unread",
				Content:    noticeFor(year),
				Link:       fmt.Sprintf("/annual-recap/%d", year),
				Ref:        msgModel.Ref{SubjectKind: "annual_recap", SubjectID: int64(year)},
			}); err != nil {
				return fmt.Errorf("user %d: %w", id, err)
			}
		}
		return nil
	})
	return len(ids), err
}
