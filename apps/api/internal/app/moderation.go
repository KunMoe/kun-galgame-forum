package app

import (
	"context"
	"log/slog"
	"time"

	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/internal/platform/setting"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
	topicService "kun-galgame-api/internal/platform/topic/service"
	"kun-galgame-api/internal/platform/trust/enforce"
	"kun-galgame-api/internal/platform/trust/gate"
	wallService "kun-galgame-api/internal/platform/wall/service"
	"kun-galgame-api/pkg/communityclient"
	"kun-galgame-api/pkg/trustclient"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newTrustGates are the check before a write and the scan after it; both follow
// a site setting.
func newTrustGates(trust *trustclient.Client, settings *setting.Store) (*gate.CheckService, *gate.ScanService) {
	var checker gate.Checker
	var scanner gate.Scanner
	if trust.Configured() {
		checker, scanner = trust, trust
	}
	check := gate.NewCheckService(checker).Switched(func() bool { return settings.Bool(setting.TrustCheckEnabled) })
	scan := gate.NewScanService(scanner).Switched(func() bool { return settings.Bool(setting.TrustScanEnabled) })
	slog.Info("trust check gate and shadow scan follow the site settings trust.check_enabled / trust.scan_enabled",
		"trust_configured", trust.Configured(), "check_enabled", check.Enabled(), "scan_enabled", scan.Enabled())
	return check, scan
}

// registerSubjectKinds tells the trust service what this site may report to it.
func registerSubjectKinds(trust *trustclient.Client) {
	if !trust.Configured() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	results, err := trust.EnsureSubjectKinds(ctx, gate.CanonicalSubjectKindItems())
	if err != nil {
		slog.Warn("trust subject-kind ensure failed (non-fatal)", "err", err)
		return
	}
	changed := make([]string, 0, len(results))
	for _, r := range results {
		if r.Result != "unchanged" {
			changed = append(changed, r.Key+"="+r.Result)
		}
	}
	slog.Info("trust subject kinds registered", "changed", changed, "total", len(results))
}

// newEnforcement is what a decision of the trust service does to our own content.
func newEnforcement(pool *pgxpool.Pool, community *communityclient.Client) *enforce.Service {
	topics := topicRepo.NewTopicRepository(pool)
	replies := topicRepo.NewReplyRepository(pool)
	comments := topicRepo.NewCommentRepository(pool)
	removals := topicService.NewRemovals(topics, replies, comments)
	galgameComments := wallService.NewGalgameCommentEnforcer(community, galgameRepo.NewWorks(pool))

	hideTopic := func(ctx context.Context, id int) error {
		return topics.UpdateFields(ctx, id, map[string]any{"status": 1, "hidden_by": "trust"})
	}
	return enforce.NewService(pool, enforce.Registry{
		"forum_topic": {
			Hide:   hideTopic,
			Remove: hideTopic,
			AuthorID: func(ctx context.Context, id int) (int, error) {
				t, err := topics.FindByID(ctx, id)
				if err != nil {
					return 0, nil
				}
				return t.UserID, nil
			},
		},
		"forum_reply": {
			Hide:   func(ctx context.Context, id int) error { return replies.SetStatus(ctx, id, 1) },
			Remove: removals.Reply,
			AuthorID: func(ctx context.Context, id int) (int, error) {
				r, err := replies.FindByID(ctx, id)
				if err != nil {
					return 0, nil
				}
				return r.UserID, nil
			},
		},
		"forum_comment": {
			Hide:   func(ctx context.Context, id int) error { return comments.SetStatus(ctx, id, 1) },
			Remove: removals.Comment,
			AuthorID: func(ctx context.Context, id int) (int, error) {
				c, err := comments.FindCommentByID(ctx, id)
				if err != nil {
					return 0, nil
				}
				return c.UserID, nil
			},
		},
		"galgame_comment": {
			Hide:     galgameComments.Tombstone,
			Remove:   galgameComments.Tombstone,
			AuthorID: galgameComments.AuthorID,
		},
	}, nil)
}
