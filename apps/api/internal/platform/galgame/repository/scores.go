package repository

import (
	"context"
	"math"
	"strconv"
	"sync"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/repository/sqlcgen"
)

const bayesianPriorC = 10.0

func RatingPriorMean(ctx context.Context, db database.Conn) (float64, error) {
	return sqlcgen.New(db).GetRatingPriorMean(ctx)
}

// The prior is an AVG over every rating, and the card scores, rating-sorted
// lists and the rating ranking ran it on each request: ~7M calls by
// 2026-10-31, the top forum query by DB time. Every caller must use this.
const ratingPriorTTL = 5 * time.Minute

var ratingPrior struct {
	sync.Mutex
	mean float64
	at   time.Time
}

func CachedRatingPriorMean(ctx context.Context, db database.Conn) float64 {
	ratingPrior.Lock()
	defer ratingPrior.Unlock()
	if time.Since(ratingPrior.at) < ratingPriorTTL {
		return ratingPrior.mean
	}
	if m, err := RatingPriorMean(context.WithoutCancel(ctx), db); err == nil {
		ratingPrior.mean, ratingPrior.at = m, time.Now()
	}
	return ratingPrior.mean
}

// RatingPriorMean is the mean every work's score is pulled towards.
func (r *Lists) RatingPriorMean(ctx context.Context) float64 {
	return CachedRatingPriorMean(ctx, r.pool)
}

// bayesianExpr is a work's score over the rt columns of ratingAggJoin.
func (r *Lists) bayesianExpr(ctx context.Context) string {
	m := CachedRatingPriorMean(ctx, r.pool)
	c := strconv.FormatFloat(bayesianPriorC, 'f', -1, 64)
	ms := strconv.FormatFloat(m, 'f', 6, 64)
	return "(" + c + " * " + ms + " + COALESCE(rt.rsum, 0)) / (" +
		c + " + COALESCE(rt.rcnt, 0))"
}

type RatingInfo struct {
	Score float64
	Count int
}

func (r *Lists) BayesianRatings(ctx context.Context, ids []int) (map[int]RatingInfo, error) {
	out := make(map[int]RatingInfo, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	m := CachedRatingPriorMean(ctx, r.pool)
	rows, err := r.q.SumRatings(ctx, ids)
	for _, row := range rows {
		score := (bayesianPriorC*m + row.Total) / (bayesianPriorC + float64(row.Votes))
		out[row.WorkID] = RatingInfo{Score: math.Round(score*10) / 10, Count: row.Votes}
	}
	return out, err
}

type ResourceAxes struct {
	Platforms map[string]bool
	Languages map[string]bool
}

func (r *Lists) FindResourceAxesBatch(ctx context.Context, workIDs []int) (map[int]ResourceAxes, error) {
	out := make(map[int]ResourceAxes, len(workIDs))
	if len(workIDs) == 0 {
		return out, nil
	}
	rows, err := r.q.ListResourceAxes(ctx, workIDs)
	for _, row := range rows {
		axes, ok := out[row.WorkID]
		if !ok {
			axes = ResourceAxes{Platforms: map[string]bool{}, Languages: map[string]bool{}}
			out[row.WorkID] = axes
		}
		if row.Axis == "platform" {
			axes.Platforms[row.Key] = true
		} else {
			axes.Languages[row.Key] = true
		}
	}
	return out, err
}
