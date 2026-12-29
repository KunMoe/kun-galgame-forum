package annualrecap

import (
	"context"
	"encoding/json"
	"fmt"
	mathrand "math/rand/v2"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/annualrecap/sqlcgen"
	msgModel "kun-galgame-api/internal/platform/message/model"
	msgRepo "kun-galgame-api/internal/platform/message/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Recap sqlcgen.AnnualRecap

func (r Recap) Snapshot() (Snapshot, error) {
	var s Snapshot
	err := json.Unmarshal(r.Data, &s)
	return s, err
}

type Topic = sqlcgen.GetTopicRow

type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool, q: sqlcgen.New(pool)} }

func (s *Store) List(ctx context.Context, userID int) ([]Recap, error) {
	rows, err := s.q.ListRecaps(ctx, userID)
	out := make([]Recap, len(rows))
	for i, r := range rows {
		out[i] = Recap{UserID: r.UserID, Year: r.Year, IsPublic: r.IsPublic, ViewedAt: r.ViewedAt}
	}
	return out, err
}

func one(row sqlcgen.AnnualRecap, err error) (*Recap, error) {
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	recap := Recap(row)
	return &recap, nil
}

// Get is nil when the user has no recap of the year.
func (s *Store) Get(ctx context.Context, userID, year int) (*Recap, error) {
	return one(s.q.GetRecap(ctx, sqlcgen.GetRecapParams{UserID: userID, Year: year}))
}

// Public is the newest recap the user has published.
func (s *Store) Public(ctx context.Context, userID int) (*Recap, error) {
	return one(s.q.GetPublicRecap(ctx, userID))
}

func (s *Store) SetPublic(ctx context.Context, userID, year int, public bool) error {
	return s.q.SetPublic(ctx, sqlcgen.SetPublicParams{IsPublic: public, UserID: userID, Year: year})
}

func (s *Store) Topic(ctx context.Context, id, authorID int, forPublic bool) (*Topic, error) {
	row, err := s.q.GetTopic(ctx, sqlcgen.GetTopicParams{ID: id, AuthorID: authorID, ForPublic: forPublic})
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UnviewedYear is the newest year whose recap the user has not opened, or nil.
func (s *Store) UnviewedYear(ctx context.Context, userID int) (*int, error) {
	years, err := s.q.ListUnviewedYears(ctx, userID)
	if err != nil || len(years) == 0 {
		return nil, err
	}
	return &years[0], nil
}

func (s *Store) MarkViewed(ctx context.Context, userID, year int) error {
	return s.q.MarkViewed(ctx, sqlcgen.MarkViewedParams{UserID: userID, Year: year})
}

// SetFeedback replaces the user's message; an empty one takes it back.
func (s *Store) SetFeedback(ctx context.Context, userID, year int, text string) error {
	return s.q.SetFeedback(ctx, sqlcgen.SetFeedbackParams{Feedback: text, UserID: userID, Year: year})
}

func (s *Store) Site(ctx context.Context, year int) (*Site, error) {
	row, err := s.q.GetSite(ctx, year)
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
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
	return s.q.SaveSite(ctx, sqlcgen.SaveSiteParams{Year: year, Data: data})
}

type Ranked struct {
	UserID       int
	GalgameIndex int
	Persona      Persona
	Rank         int
}

// Ranking gives equal scores the same rank and lists them by user id.
func (s *Store) Ranking(ctx context.Context, year, offset, limit int) ([]Ranked, int, error) {
	total, err := s.q.CountRecaps(ctx, year)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.q.ListRanking(ctx, sqlcgen.ListRankingParams{Year: year, PageLimit: limit, PageOffset: offset})
	out := make([]Ranked, len(rows))
	for i, r := range rows {
		out[i] = Ranked{UserID: r.UserID, GalgameIndex: r.GalgameIndex, Persona: Persona(r.Persona), Rank: r.Rank}
	}
	return out, total, err
}

// RankOf counts who scored higher.
func (s *Store) RankOf(ctx context.Context, year, index int) (rank, total int, err error) {
	row, err := s.q.CountAbove(ctx, sqlcgen.CountAboveParams{Index: index, Year: year})
	return row.Above + 1, row.Total, err
}

type Published struct {
	UserID    int
	Year      int
	Persona   Persona
	UpdatedAt time.Time
}

func (s *Store) PublishedPage(ctx context.Context, offset, limit int) ([]Published, int, error) {
	total, err := s.q.CountPublished(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.q.ListPublished(ctx, sqlcgen.ListPublishedParams{PageLimit: limit, PageOffset: offset})
	out := make([]Published, len(rows))
	for i, r := range rows {
		out[i] = Published{UserID: r.UserID, Year: r.Year, Persona: Persona(r.Persona), UpdatedAt: r.UpdatedAt}
	}
	return out, total, err
}

type Usage = sqlcgen.GetUsageRow

func (s *Store) Usage(ctx context.Context, year int) (Usage, error) { return s.q.GetUsage(ctx, year) }

func (s *Store) FeedbackPage(ctx context.Context, year, offset, limit int) ([]Recap, int, error) {
	total, err := s.q.CountFeedback(ctx, year)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.q.ListFeedback(ctx, sqlcgen.ListFeedbackParams{Year: year, PageLimit: limit, PageOffset: offset})
	out := make([]Recap, len(rows))
	for i, r := range rows {
		out[i] = Recap{UserID: r.UserID, Year: r.Year, Feedback: r.Feedback, FeedbackAt: r.FeedbackAt}
	}
	return out, total, err
}

// Save writes one recap per user.
func (s *Store) Save(ctx context.Context, year int, users []*Source) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for _, u := range users {
			snap := u.Snapshot()
			data, err := json.Marshal(snap)
			if err != nil {
				return err
			}
			if err := q.SaveRecap(ctx, sqlcgen.SaveRecapParams{UserID: u.UserID, Year: year, Data: data, GalgameIndex: snap.GalgameIndex}); err != nil {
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
	return s.q.CountNotices(ctx, int64(year))
}

// Notify tells every user who has this year's recap, once: running it again
// skips the users already told.
func (s *Store) Notify(ctx context.Context, year int) (int, error) {
	ids, err := s.q.ListRecipients(ctx, year)
	if err != nil {
		return 0, err
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		for _, id := range ids {
			if err := msgRepo.InsertOnce(ctx, tx, &msgModel.Message{
				ReceiverID: id,
				Type:       "notice",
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
