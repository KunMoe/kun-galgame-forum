package annualrecap

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"kun-galgame-api/internal/platform/moemoepoint"
)

// A draw is normal around MinDraw and folded onto the side above it, so the
// commonest prize is the smallest. The owner wants fewer than one draw in
// twenty above 300 and still a real chance of a big one: the spread puts one in
// 27 above 300, and one draw in 200 is a jackpot instead, anything from
// jackpotFrom to MaxDraw alike. The mean draw is about 149.
const (
	MinDraw      = 50
	MaxDraw      = 1007
	drawSpread   = 120.0
	jackpotFrom  = 500
	jackpotShare = 0.005
)

func drawPoints(r *rand.Rand) int {
	if r.Float64() < jackpotShare {
		return jackpotFrom + r.IntN(MaxDraw-jackpotFrom+1)
	}
	return min(MaxDraw, MinDraw+int(math.Round(math.Abs(r.NormFloat64())*drawSpread)))
}

var (
	ErrAlreadyDrawn = errors.New("annual recap: already drawn")
	ErrGrantFailed  = errors.New("annual recap: grant failed")
)

type AwardFunc func(userID, delta int, reason, ref, idempotencyKey string) error

// Draw gives the user their one draw of the year. The number is stored before
// it is granted, and the grant's key is fixed, so a failed or repeated request
// can neither draw a better number nor pay twice. It returns nil when the user
// has no recap.
func (s *Store) Draw(ctx context.Context, userID, year int, award AwardFunc) (*Recap, error) {
	db := s.db.WithContext(ctx)
	if err := db.Exec(`UPDATE annual_recap SET draw_points = ? WHERE user_id = ? AND year = ? AND draw_points IS NULL`,
		drawPoints(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))), userID, year).Error; err != nil {
		return nil, err
	}
	row, err := s.Get(ctx, userID, year)
	if err != nil || row == nil {
		return nil, err
	}
	if row.DrawnAt != nil {
		return nil, ErrAlreadyDrawn
	}
	if err := award(userID, *row.DrawPoints, moemoepoint.ReasonContentApproved,
		moemoepoint.Ref("annual_recap", year),
		moemoepoint.Key("annual_recap_draw", fmt.Sprintf("%d_%d", year, userID))); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrGrantFailed, err)
	}
	now := time.Now()
	row.DrawnAt = &now
	return row, db.Exec(`UPDATE annual_recap SET drawn_at = ? WHERE user_id = ? AND year = ?`, now, userID, year).Error
}
