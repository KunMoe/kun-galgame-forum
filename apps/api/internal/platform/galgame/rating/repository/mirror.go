package repository

import (
	"context"
	"errors"
	"time"

	"kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/galgame/rating/repository/sqlcgen"
)

const (
	HeldDeleted = "deleted"
	HeldMerged  = "merged"
)

// MirrorRating writes NextMoe's copy of one rating over the local row with the
// same id, keeping the forum's own columns. NextMoe keys ratings on (user,
// work) too, so another local rating of the same person and work is one a merge
// folded away: it goes first, or the unique key would refuse the new one, and
// it is held rather than dropped. A rating held earlier gets its forum-only
// columns and likes back.
func (s *Store) MirrorRating(ctx context.Context, r model.GalgameRating) error {
	return s.InTx(ctx, func(tx *Tx) error {
		replaced, err := tx.q.ListReplacedRatings(ctx, sqlcgen.ListReplacedRatingsParams{UserID: r.UserID, WorkID: r.WorkID, ID: r.ID})
		if err != nil {
			return err
		}
		for _, id := range replaced {
			if err := tx.hold(ctx, id, HeldMerged); err != nil {
				return err
			}
		}
		if err := tx.q.UpsertRating(ctx, sqlcgen.UpsertRatingParams(r)); err != nil {
			return err
		}
		return tx.unhold(ctx, r.ID)
	})
}

// HoldRating takes a rating out of every read with its likes, to be written
// back if NextMoe sends it again. A purged author's rating is dropped instead.
func (s *Store) HoldRating(ctx context.Context, id int, reason string) error {
	return s.InTx(ctx, func(tx *Tx) error { return tx.hold(ctx, id, reason) })
}

func (tx *Tx) hold(ctx context.Context, id int, reason string) error {
	if err := tx.q.HoldRating(ctx, sqlcgen.HoldRatingParams{Reason: reason, ID: id}); err != nil {
		return err
	}
	return tx.q.DeleteRating(ctx, id)
}

func (tx *Tx) unhold(ctx context.Context, id int) error {
	n, err := tx.q.RestoreHeldColumns(ctx, id)
	if err != nil || n == 0 {
		return err
	}
	if err := tx.q.RestoreHeldLikes(ctx, id); err != nil {
		return err
	}
	if err := tx.q.RecountLikes(ctx, id); err != nil {
		return err
	}
	return tx.q.DeleteHeld(ctx, id)
}

// PurgeHeldRatings drops the ratings a merge folded once the merge can no
// longer be undone.
func (s *Store) PurgeHeldRatings(ctx context.Context, before time.Time) (int64, error) {
	return s.q.PurgeHeld(ctx, sqlcgen.PurgeHeldParams{Reason: HeldMerged, Before: before})
}

func (s *Store) HeldRatingUsers(ctx context.Context) ([]int, error) { return s.q.ListHeldUsers(ctx) }

func (s *Store) DropHeldRatingsOf(ctx context.Context, userIDs []int) (int64, error) {
	if len(userIDs) == 0 {
		return 0, nil
	}
	return s.q.DeleteHeldOf(ctx, userIDs)
}

func (s *Store) ParkGoneRating(ctx context.Context, id int, workID int64) error {
	return s.q.ParkGone(ctx, sqlcgen.ParkGoneParams{RatingID: id, WorkID: int(workID)})
}

func (s *Store) UnparkGoneRating(ctx context.Context, id int) error { return s.q.UnparkGone(ctx, id) }

// ParkedGoneRatings maps each parked rating id to the work it went with.
func (s *Store) ParkedGoneRatings(ctx context.Context) (map[int]int64, error) {
	rows, err := s.q.ListParkedGone(ctx)
	out := make(map[int]int64, len(rows))
	for _, r := range rows {
		out[r.RatingID] = int64(r.WorkID)
	}
	return out, err
}

type HeldRef = sqlcgen.ListHeldOnListedWorksRow

// DeletedHoldsOnListedWorks lists the ratings held for a deleted work that the
// forum lists again, or has no row for.
func (s *Store) DeletedHoldsOnListedWorks(ctx context.Context) ([]HeldRef, error) {
	return s.q.ListHeldOnListedWorks(ctx, HeldDeleted)
}

func (s *Store) DropDeletedHold(ctx context.Context, id int) error {
	return s.q.DeleteHeldFor(ctx, sqlcgen.DeleteHeldForParams{ID: id, Reason: HeldDeleted})
}

// DropRating removes a rating NextMoe deleted; its likes cascade with it.
func (s *Store) DropRating(ctx context.Context, id int) error { return s.q.DeleteRating(ctx, id) }

// DropUserRating removes the person's rating of a work after they cleared it.
func (s *Store) DropUserRating(ctx context.Context, userID, workID int) error {
	return s.q.DeleteUserRating(ctx, sqlcgen.DeleteUserRatingParams{UserID: userID, WorkID: workID})
}

// RatingOwner answers whose rating id is and of which work.
func (s *Store) RatingOwner(ctx context.Context, id int) (userID, workID int, ok bool, err error) {
	r, err := s.Get(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return 0, 0, false, nil
	}
	return r.UserID, r.WorkID, err == nil, err
}
