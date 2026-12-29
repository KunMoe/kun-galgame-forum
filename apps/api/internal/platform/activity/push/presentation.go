package push

import (
	"context"
	"log/slog"

	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	pushRepo "kun-galgame-api/internal/platform/activity/push/repository"
	"kun-galgame-api/pkg/communityclient"
)

type (
	presentationKey   = pushRepo.Anchor
	presentationClaim = pushRepo.AnchorClaim
)

func claimKey(c presentationClaim) presentationKey {
	return presentationKey{Kind: c.AnchorKind, ID: c.AnchorID}
}

type Presenter struct {
	outbox    *pushRepo.Store
	community *communityclient.Client
	users     activityapiv1.Users
	catalog   activityapiv1.Catalog
	cdn       string
	origin    string
}

func NewPresenter(outbox *pushRepo.Store, community *communityclient.Client, users activityapiv1.Users, catalog activityapiv1.Catalog, cdn, origin string) *Presenter {
	return &Presenter{outbox: outbox, community: community, users: users, catalog: catalog, cdn: cdn, origin: origin}
}

func (p *Presenter) Ready() bool { return p.ready() }

func (p *Presenter) ready() bool {
	return p != nil && p.outbox.Ready() && p.users != nil && p.catalog != nil &&
		p.community != nil && p.community.Configured() && originReady(p.origin)
}

func (p *Presenter) Start() func() {
	if !p.ready() {
		slog.Info("anchor presentations: not started",
			"community", p != nil && p.community != nil && p.community.Configured(),
			"https_origin", originReady(p.origin))
		return func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		drainLoop(ctx, p.RunOnce)
	}()
	return func() {
		cancel()
		<-done
	}
}
