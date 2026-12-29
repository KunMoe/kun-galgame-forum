package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"kun-galgame-api/internal/platform/galgame/model"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	"kun-galgame-api/pkg/catalogclient"

	"github.com/redis/go-redis/v9"
)

const (
	// Losing this key replays every rating NextMoe holds, which is not a fault:
	// the mirror upserts by id. Deleting it is how the mirror is rebuilt.
	RatingMirrorCursorKey = "catalog:ratings:changes:cursor"

	ratingMirrorTimeout = 5 * time.Minute
	ratingMirrorPages   = 100
)

type ratingFeed interface {
	RatingChanges(ctx context.Context, cursor string) (*catalogclient.RatingChangePage, error)
}

type ratingMirrorStore interface {
	MirrorRating(ctx context.Context, r model.GalgameRating) error
	DropRating(ctx context.Context, id int) error
	HoldRating(ctx context.Context, id int, reason string) error
	PurgeHeldRatings(ctx context.Context, before time.Time) (int64, error)
	RatingOwner(ctx context.Context, id int) (userID, workID int, ok bool, err error)
	ParkGoneRating(ctx context.Context, id int, workID int64) error
	UnparkGoneRating(ctx context.Context, id int) error
	ParkedGoneRatings(ctx context.Context) (map[int]int64, error)
}

// workFate answers ratingRepo.HeldDeleted or ratingRepo.HeldMerged when catalog
// deleted or merged the work, and "" while it is live.
type workFate func(ctx context.Context, workID int64) (string, error)

// currentRating answers the person's rating of the work as NextMoe holds it now.
type currentRating func(ctx context.Context, userID, workID int64) (id int64, found bool, err error)

const (
	heldMergedFor = 31 * 24 * time.Hour

	// ratingLive: NextMoe still holds the rating as the person's own, so the
	// gone is stale and a later change brings it back. Dropping it then would
	// lose the forum's own columns and likes.
	ratingLive = "live"
)

// RatingMirror keeps galgame_rating equal to NextMoe's ratings off
// /v2/ratings/changes, on every work whether or not the forum has a local row
// for it. NextMoe owns the ratings since 2026-10-11.
type RatingMirror struct {
	feed    ratingFeed
	store   ratingMirrorStore
	rdb     *redis.Client
	clients map[string]bool
	fate    workFate
	current currentRating

	running sync.Mutex
}

// WithCurrentRating lets the mirror recognise a rating a merge folded on the
// surviving work when the merged rating is not in the same page.
func (m *RatingMirror) WithCurrentRating(current currentRating) *RatingMirror {
	m.current = current
	return m
}

// WithWorkFate lets the mirror tell a rating its author deleted from one
// NextMoe took off with its work: deleted with it (infra #454) or folded as the
// older of one person's two ratings when it was merged (#455). All arrive as
// gone: true; the last two come back when the deletion or merge is undone, so
// they are held, not dropped.
func (m *RatingMirror) WithWorkFate(fate workFate) *RatingMirror {
	m.fate = fate
	return m
}

// NewRatingMirror takes the OAuth clients whose ratings were written through
// this forum: the web's own and the forum's apps.
func NewRatingMirror(feed ratingFeed, store ratingMirrorStore, rdb *redis.Client, localClients []string) *RatingMirror {
	clients := make(map[string]bool, len(localClients))
	for _, c := range localClients {
		if c != "" {
			clients[c] = true
		}
	}
	return &RatingMirror{feed: feed, store: store, rdb: rdb, clients: clients}
}

// WrittenHere is the forum's test for "this site wrote it". NextMoe binds
// moyu's client to the kungal site as well, so the site name cannot answer it.
func (m *RatingMirror) WrittenHere(clientID string) bool {
	return m.clients[clientID]
}

func (m *RatingMirror) Row(r *catalogclient.Rating) model.GalgameRating {
	a := r.Aspects
	row := model.GalgameRating{
		ID: int(r.ID), WorkID: int(r.WorkID), UserID: int(r.UserID), Overall: r.Overall,
		Art: aspect(a.Art), Story: aspect(a.Story), Music: aspect(a.Music), Character: aspect(a.Character),
		Route: aspect(a.Route), System: aspect(a.System), Voice: aspect(a.Voice), ReplayValue: aspect(a.ReplayValue),
		Recommend: r.Recommend, SpoilerLevel: r.SpoilerLevel, ShortSummary: r.ShortSummary,
		ShortSummaryHTML: r.ShortSummaryHTML, ShortSummaryText: r.ShortSummaryText,
		ShortSummaryHasSpoiler: r.ShortSummaryHasSpoiler,
		ClientID:               r.ClientID, Site: r.Site, WrittenHere: m.WrittenHere(r.ClientID),
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	if s := r.WorkState; s != nil {
		state := s.State
		row.AuthorState, row.AuthorCompletion = &state, s.Completion
	}
	return row
}

func aspect(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

func (m *RatingMirror) Run(ctx context.Context) {
	if m == nil || m.feed == nil || m.store == nil || m.rdb == nil {
		return
	}
	if !m.running.TryLock() {
		slog.Info("评分镜像仍在进行, 跳过本轮")
		return
	}
	defer m.running.Unlock()

	ctx, cancel := context.WithTimeout(ctx, ratingMirrorTimeout)
	defer cancel()

	cursor, err := m.rdb.Get(ctx, RatingMirrorCursorKey).Result()
	if err != nil && err != redis.Nil {
		slog.Warn("读取评分镜像游标失败 (本轮跳过)", "error", err)
		return
	}
	bootstrap := cursor == ""
	m.retryGone(ctx)

	var seen, written, dropped, pages int
	for ; pages < ratingMirrorPages; pages++ {
		page, err := m.feed.RatingChanges(ctx, cursor)
		if err != nil {
			slog.Warn("评分镜像信道拉取失败, 游标保持不动", "pages", pages, "error", err)
			break
		}
		seen += len(page.Items)
		w, d, err := m.apply(ctx, page.Items)
		written += w
		dropped += d
		if err != nil {
			slog.Error("评分镜像写入失败, 游标保持不动", "pages", pages, "error", err)
			break
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
		if err := m.rdb.Set(ctx, RatingMirrorCursorKey, cursor, 0).Err(); err != nil {
			slog.Warn("写入评分镜像游标失败, 下轮将重放本页", "error", err)
			break
		}
	}
	if n, err := m.store.PurgeHeldRatings(ctx, time.Now().Add(-heldMergedFor)); err != nil {
		slog.Warn("评分镜像: 清理合并期满的暂存评分失败", "error", err)
	} else if n > 0 {
		slog.Info("评分镜像: 已清理合并期满的暂存评分", "count", n)
	}
	if seen == 0 {
		return
	}
	slog.Info("评分镜像同步完成", "bootstrap", bootstrap, "pages", pages, "changes", seen,
		"written", written, "dropped", dropped)
}

func (m *RatingMirror) apply(ctx context.Context, items []catalogclient.RatingChange) (written, dropped int, err error) {
	fates := map[int64]string{}
	live := map[[2]int64]int64{}
	for _, it := range items {
		if !it.Gone && it.Rating != nil {
			live[[2]int64{it.Rating.UserID, it.Rating.WorkID}] = it.ID
		}
	}
	for _, it := range items {
		if it.ID <= 0 {
			continue
		}
		if it.Gone || it.Rating == nil {
			gone, err := m.settleGone(ctx, int(it.ID), it.WorkID, fates, live)
			if err != nil {
				return written, dropped, err
			}
			if gone {
				dropped++
			}
			continue
		}
		if it.Rating.WorkID <= 0 || it.Rating.UserID <= 0 {
			slog.Warn("评分镜像: 跳过缺少作品或作者的评分", "rating_id", it.ID)
			continue
		}
		if err := m.store.MirrorRating(ctx, m.Row(it.Rating)); err != nil {
			return written, dropped, err
		}
		written++
	}
	return written, dropped, nil
}

// settleGone holds a gone rating NextMoe may send back and drops the rest. It
// answers whether it dropped one. A rating catalog could not answer about is
// parked in galgame_rating_gone_retry and retried on later ticks instead of
// holding the cursor: one work that keeps failing would otherwise stop every
// rating behind it. Only a database error stops the page.
func (m *RatingMirror) settleGone(ctx context.Context, id int, goneWork int64, fates map[int64]string, live map[[2]int64]int64) (bool, error) {
	user, work, ok, err := m.store.RatingOwner(ctx, id)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, m.store.UnparkGoneRating(ctx, id)
	}
	if goneWork <= 0 {
		goneWork = int64(work)
	}
	reason, err := m.heldFor(ctx, id, int64(user), int64(work), goneWork, fates, live)
	if err != nil {
		slog.Warn("评分镜像: 无法确认评分为何被移除, 暂存待重试", "rating_id", id, "work_id", goneWork, "error", err)
		return false, m.store.ParkGoneRating(ctx, id, goneWork)
	}
	if reason == ratingLive {
		return false, m.store.UnparkGoneRating(ctx, id)
	}
	if reason != "" {
		if err := m.store.HoldRating(ctx, id, reason); err != nil {
			return false, err
		}
		return false, m.store.UnparkGoneRating(ctx, id)
	}
	if err := m.store.DropRating(ctx, id); err != nil {
		return false, err
	}
	return true, m.store.UnparkGoneRating(ctx, id)
}

func (m *RatingMirror) retryGone(ctx context.Context) {
	parked, err := m.store.ParkedGoneRatings(ctx)
	if err != nil {
		slog.Warn("评分镜像: 读取待重试的移除评分失败", "error", err)
		return
	}
	fates := map[int64]string{}
	for id, work := range parked {
		if _, err := m.settleGone(ctx, id, work, fates, nil); err != nil {
			slog.Warn("评分镜像: 重试被移除的评分失败", "rating_id", id, "error", err)
		}
	}
}

// heldFor answers why NextMoe took a gone rating away, if it may send it back:
// its work was deleted or merged, or a merge folded it as the older of the
// person's two ratings onto the surviving work, which is live. The merged
// rating then arrives live in the same page, or NextMoe already holds it as
// the person's rating of that work.
func (m *RatingMirror) heldFor(ctx context.Context, id int, user, work, goneWork int64, fates map[int64]string, live map[[2]int64]int64) (string, error) {
	if m.fate != nil {
		reason, seen := fates[goneWork]
		if !seen {
			var err error
			if reason, err = m.fate(ctx, goneWork); err != nil {
				return "", err
			}
			fates[goneWork] = reason
		}
		if reason != "" {
			return reason, nil
		}
	}
	if other, found := live[[2]int64{user, work}]; found && other != int64(id) {
		return ratingRepo.HeldMerged, nil
	}
	if m.current != nil {
		current, found, err := m.current(ctx, user, work)
		if err != nil {
			return "", err
		}
		if found && current == int64(id) {
			return ratingLive, nil
		}
		if found {
			return ratingRepo.HeldMerged, nil
		}
	}
	return "", nil
}
