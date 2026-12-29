// Package miniapp answers "which mini-apps does this topic carry" for the
// surfaces that only list topics. The home feed, the search results and the
// activity feed had each grown a private copy of the same topic_poll lookup,
// so the lottery shipped invisible in all three: a topic running one looked
// like any other topic everywhere except its own page.
package miniapp

import (
	"context"
	"log/slog"
	"slices"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/miniapp/sqlcgen"
)

// Kind must match the keys in
// apps/web/app/components/topic/miniapp/registry.ts — the frontend picks the
// badge label and icon out of that registry by this string.
const (
	KindPoll    = "poll"
	KindLottery = "lottery"
)

var order = []string{KindPoll, KindLottery}

// Lookup maps a topic id to the mini-app kinds it carries, in registry order.
func Lookup(ctx context.Context, db database.Conn, topicIDs []int) (map[int][]string, error) {
	out := map[int][]string{}
	if len(topicIDs) == 0 {
		return out, nil
	}
	rows, err := sqlcgen.New(db).ListKinds(ctx, topicIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.TopicID] = append(out[r.TopicID], r.Kind)
	}
	for _, kinds := range out {
		slices.SortFunc(kinds, func(a, b string) int { return slices.Index(order, a) - slices.Index(order, b) })
	}
	return out, nil
}

// ByTopic is Lookup for a list that shows no badge rather than fail.
func ByTopic(ctx context.Context, db database.Conn, topicIDs []int) map[int][]string {
	out, err := Lookup(ctx, db, topicIDs)
	if err != nil {
		slog.Warn("mini-app badges not read", "topics", len(topicIDs), "error", err)
		return map[int][]string{}
	}
	return out
}
