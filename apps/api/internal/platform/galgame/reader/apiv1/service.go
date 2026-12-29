package apiv1

import (
	"context"

	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/pkg/catalogclient"
)

type Catalog interface {
	MyWorks(ctx context.Context, token string, workIDs []int64) ([]catalogclient.MyWork, error)
	MyPlaytime(ctx context.Context, token string, workID int64) (*catalogclient.PlaytimeSelf, error)
	MyWorkState(ctx context.Context, token string, workID int64) (*catalogclient.WorkStateRecord, error)
	ReportPlaytime(ctx context.Context, token string, workID int64, report catalogclient.PlaytimeReport) (*catalogclient.PlaytimeRecord, error)
	DeleteMyPlaytime(ctx context.Context, token string, workID int64) error
	MyPlaytimeSources(ctx context.Context, token string, workID int64) ([]catalogclient.PlaytimeSource, error)
	DeleteMyPlaytimeSource(ctx context.Context, token string, workID int64, clientID string) error
	DeleteMyPlaytimeSources(ctx context.Context, token string, workID int64) error
	ListMyPlaytime(ctx context.Context, token, cursor string, limit int) ([]catalogclient.PlaytimeRecord, string, error)
	PutWorkState(ctx context.Context, token string, workID int64, state string, completion *string) (*catalogclient.WorkStateRecord, error)
	DeleteWorkState(ctx context.Context, token string, workID int64) error
	ListMyWorkStates(ctx context.Context, token, cursor string, limit int) ([]catalogclient.WorkStateRecord, string, error)
	WorkRecords(ctx context.Context, token string, q catalogclient.WorkRecordsQuery) (catalogclient.WorkRecordsPage, error)
	MyPrivacy(ctx context.Context, token string) (catalogclient.PrivacySettings, error)
	PatchMyPrivacy(ctx context.Context, token string, patch catalogclient.PrivacyPatch) (catalogclient.PrivacySettings, error)
	MyCompanyFollow(ctx context.Context, token string, companyID int64) (bool, error)
	FollowCompany(ctx context.Context, token string, companyID int64) error
	UnfollowCompany(ctx context.Context, token string, companyID int64) error
	ListMyCompanyFollows(ctx context.Context, token, cursor string, limit int) ([]catalogclient.CompanyFollowRecord, string, error)
	UserCompanyFollows(ctx context.Context, userID int64, cursor string, limit int) ([]catalogclient.CompanyFollowRecord, string, error)
	MyTagBlocks(ctx context.Context, token string) ([]catalogclient.TagBlock, error)
	PutTagBlock(ctx context.Context, token string, tagID int64, mode string) (*catalogclient.TagBlock, error)
	DeleteTagBlock(ctx context.Context, token string, tagID int64) error
	MyTagBlock(ctx context.Context, token string, tagID int64) (*catalogclient.TagBlock, error)
}

// Service is what one reader keeps about works: playtime, records, blocked tags
// and the companies they follow.
type Service struct {
	kernel.Kernel
	catalog Catalog
}

func New(k kernel.Kernel, catalog Catalog) *Service {
	return &Service{Kernel: k, catalog: catalog}
}
