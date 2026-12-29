package push

import (
	"context"
	"log/slog"

	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	pushRepo "kun-galgame-api/internal/platform/activity/push/repository"
	"kun-galgame-api/pkg/communityclient"
)

type (
	Key   = pushRepo.Key
	Claim = pushRepo.Claim
)

type Pusher struct {
	outbox    *pushRepo.Store
	community *communityclient.Client
	assemble  *activityapiv1.Service
	origin    string
}

func New(outbox *pushRepo.Store, community *communityclient.Client, assemble *activityapiv1.Service, origin string) *Pusher {
	return &Pusher{outbox: outbox, community: community, assemble: assemble, origin: origin}
}

func (p *Pusher) ready() bool {
	return p != nil && p.outbox.Ready() && p.assemble != nil && p.community != nil && p.community.Configured() && originReady(p.origin)
}

func (p *Pusher) Start() func() {
	if !p.ready() {
		slog.Info("activity push: not started", "community", p != nil && p.community != nil && p.community.Configured(), "https_origin", originReady(p.origin))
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
