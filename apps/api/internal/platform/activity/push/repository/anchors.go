package repository

import (
	"context"

	"kun-galgame-api/internal/platform/activity/push/repository/sqlcgen"
)

// Anchor names the subject of a community thread.
type Anchor struct {
	Kind int
	ID   string
}

type (
	AnchorClaim   = sqlcgen.AnchorPresentationQueue
	SentAnchorRow = sqlcgen.ListSentAnchorsRow
	ResourceRow   = sqlcgen.ListResourcesRow
	RatingRow     = sqlcgen.ListRatingsRow
	QuizRow       = sqlcgen.ListQuizzesRow
	ToolsetRow    = sqlcgen.ListToolsetsRow
	WebsiteRow    = sqlcgen.ListWebsitesRow
)

func (s *Store) ClaimAnchors(ctx context.Context, limit int) ([]AnchorClaim, error) {
	return s.q.ListQueuedAnchors(ctx, limit)
}

func (s *Store) SentAnchors(ctx context.Context, keys []Anchor) (map[Anchor]SentAnchorRow, error) {
	out := map[Anchor]SentAnchorRow{}
	if len(keys) == 0 {
		return out, nil
	}
	in := sqlcgen.ListSentAnchorsParams{}
	for _, k := range keys {
		in.Kinds, in.Ids = append(in.Kinds, k.Kind), append(in.Ids, k.ID)
	}
	rows, err := s.q.ListSentAnchors(ctx, in)
	for _, r := range rows {
		out[Anchor{Kind: r.AnchorKind, ID: r.AnchorID}] = r
	}
	return out, err
}

func (s *Store) SaveSentAnchor(ctx context.Context, k Anchor, rev int64, removed bool) error {
	return s.q.SaveSentAnchor(ctx, sqlcgen.SaveSentAnchorParams{AnchorKind: k.Kind, AnchorID: k.ID, Revision: rev, Removed: removed})
}

func (s *Store) AckAnchors(ctx context.Context, claims []AnchorClaim) error {
	for _, c := range claims {
		if err := s.q.AckAnchor(ctx, sqlcgen.AckAnchorParams{AnchorKind: c.AnchorKind, AnchorID: c.AnchorID, Enqueued: c.Enqueued}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) EnqueueAnchor(ctx context.Context, k Anchor) error {
	return s.q.EnqueueAnchor(ctx, sqlcgen.EnqueueAnchorParams{AnchorKind: k.Kind, AnchorID: k.ID})
}

// PageAnchors walks everything on this site a thread can hang on, in key order.
func (s *Store) PageAnchors(ctx context.Context, after *Anchor, limit int) ([]Anchor, error) {
	if after == nil {
		after = &Anchor{}
	}
	rows, err := s.q.ListAnchors(ctx, sqlcgen.ListAnchorsParams{AfterKind: after.Kind, AfterID: after.ID, PageLimit: limit})
	out := make([]Anchor, len(rows))
	for i, r := range rows {
		out[i] = Anchor{Kind: r.AnchorKind, ID: r.AnchorID}
	}
	return out, err
}

// lookup reads the rows of ids, if there are any, keyed by id.
func lookup[Row any, K comparable](ctx context.Context, ids []K, read func(context.Context, []K) ([]Row, error), id func(Row) K) (map[K]Row, error) {
	out := make(map[K]Row, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := read(ctx, ids)
	for _, r := range rows {
		out[id(r)] = r
	}
	return out, err
}

func (s *Store) Resources(ctx context.Context, ids []int) (map[int]ResourceRow, error) {
	return lookup(ctx, ids, s.q.ListResources, func(r ResourceRow) int { return r.ID })
}

func (s *Store) Ratings(ctx context.Context, ids []int) (map[int]RatingRow, error) {
	return lookup(ctx, ids, s.q.ListRatings, func(r RatingRow) int { return r.ID })
}

func (s *Store) Quizzes(ctx context.Context, ids []int64) (map[int64]QuizRow, error) {
	return lookup(ctx, ids, s.q.ListQuizzes, func(r QuizRow) int64 { return r.ID })
}

func (s *Store) QuizWorks(ctx context.Context, ids []int64) (map[int64][]int, error) {
	out := map[int64][]int{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.ListQuizWorks(ctx, ids)
	for _, r := range rows {
		out[r.QuizID] = append(out[r.QuizID], r.WorkID)
	}
	return out, err
}

// WalkthroughWorks reads the work off the comments about a walkthrough: the
// walkthrough itself is catalog's and has no row here.
func (s *Store) WalkthroughWorks(ctx context.Context, ids []int64) (map[int64]int, error) {
	rows, err := lookup(ctx, ids, s.q.ListWalkthroughWorks, func(r sqlcgen.ListWalkthroughWorksRow) int64 { return r.ID })
	out := make(map[int64]int, len(rows))
	for id, r := range rows {
		out[id] = r.WorkID
	}
	return out, err
}

func (s *Store) Toolsets(ctx context.Context, ids []int) (map[int]ToolsetRow, error) {
	return lookup(ctx, ids, s.q.ListToolsets, func(r ToolsetRow) int { return r.ID })
}

func (s *Store) Websites(ctx context.Context, ids []int) (map[int]WebsiteRow, error) {
	return lookup(ctx, ids, s.q.ListWebsites, func(r WebsiteRow) int { return r.ID })
}

func (s *Store) PublishedWorks(ctx context.Context, ids []int) (map[int]bool, error) {
	out := make(map[int]bool, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	published, err := s.q.ListPublished(ctx, ids)
	for _, id := range published {
		out[id] = true
	}
	return out, err
}
