// Package chat serves the NextMoe chat service under /api/v1/chat.
package chat

import (
	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/relay"
)

const mountPath = httpapi.Prefix + "/chat/"

type Relay struct{ service relay.Service }

func NewRelay(origin string, resolver httpapi.IdentityResolver) *Relay {
	return &Relay{service: relay.Service{
		Origin: origin, Prefix: "/v2/chat/", Mount: mountPath, Resolver: resolver, Client: relay.Client(),
	}}
}

func (r *Relay) Mount(mux httpapi.Mux) { r.service.Register(mux) }
