// Package galgame assembles the galgame slices. Each one owns its operations and
// depends on the kernel, never on a sibling's internals.
package galgame

import (
	collectionapiv1 "kun-galgame-api/internal/platform/galgame/collection/apiv1"
	collectionRepo "kun-galgame-api/internal/platform/galgame/collection/repository"
	"kun-galgame-api/internal/platform/galgame/kernel"
	partnerapiv1 "kun-galgame-api/internal/platform/galgame/partner/apiv1"
	readerapiv1 "kun-galgame-api/internal/platform/galgame/reader/apiv1"
	"kun-galgame-api/internal/platform/galgame/repository"
	submissionapiv1 "kun-galgame-api/internal/platform/galgame/submission/apiv1"
	workapiv1 "kun-galgame-api/internal/platform/galgame/work/apiv1"
	"kun-galgame-api/internal/platform/storelink"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/letmoeclient"
	"kun-galgame-api/pkg/moyuclient"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Deps struct {
	// Works is the catalog as this site's key reads it. Votes, Folders, Reader
	// and Claims are the parts of its user plane, called with the reader's own
	// token; one client serves all four.
	Works   kernel.WorkCatalog
	Votes   workapiv1.Catalog
	Folders collectionapiv1.Catalog
	Reader  readerapiv1.Catalog
	Claims  submissionapiv1.Catalog

	Users      kernel.UserLookup
	Award      kernel.AwardFunc
	Check      *gate.CheckService
	Scan       *gate.ScanService
	StoreLinks *storelink.Resolver
	Moyu       *moyuclient.Client
	Letmoe     *letmoeclient.Client

	Pool  *pgxpool.Pool
	Redis *redis.Client
	CDN   string
}

type Module struct {
	Works       *workapiv1.Service
	Collections *collectionapiv1.Service
	Reader      *readerapiv1.Service
	Submissions *submissionapiv1.Service
	Partners    *partnerapiv1.Service
}

func New(d Deps) *Module {
	k := kernel.New(d.Works, d.Users, d.Redis, d.CDN, d.Pool, d.Award)
	var lists *repository.Lists
	var collections *collectionRepo.Store
	if d.Pool != nil {
		lists = repository.NewLists(d.Pool)
		collections = collectionRepo.NewStore(d.Pool)
	}
	return &Module{
		Works:       workapiv1.New(k, d.Votes, lists, d.StoreLinks),
		Collections: collectionapiv1.New(k, d.Folders, collections, d.Check, d.Scan),
		Reader:      readerapiv1.New(k, d.Reader),
		Submissions: submissionapiv1.New(k, d.Claims, d.Check, d.Scan),
		Partners:    partnerapiv1.New(k, d.Moyu, d.Letmoe),
	}
}

// Register publishes the operations. Without a module they are published all the
// same, for the document, and answer 500.
func (m *Module) Register(api huma.API) {
	if m == nil {
		m = &Module{}
	}
	m.Works.Register(api)
	m.Collections.Register(api)
	m.Reader.Register(api)
	m.Submissions.Register(api)
	m.Partners.Register(api)
}
