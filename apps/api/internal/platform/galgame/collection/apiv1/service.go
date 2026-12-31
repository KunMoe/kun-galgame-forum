package apiv1

import (
	"context"

	collectionRepo "kun-galgame-api/internal/platform/galgame/collection/repository"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/catalogclient"

	"golang.org/x/sync/singleflight"
)

type Catalog interface {
	MyFoldersContaining(ctx context.Context, token string, workID int64) ([]catalogclient.Folder, error)
	MyFolderHoldings(ctx context.Context, token string, workIDs []int64) ([]catalogclient.FolderHolding, error)
	MyFolders(ctx context.Context, token string) ([]catalogclient.Folder, error)
	MyFolder(ctx context.Context, token string, folderID int64) (*catalogclient.Folder, error)
	FolderPreviewItems(ctx context.Context, token string, folderID int64, n int) ([]catalogclient.FolderItem, error)
	MyFolderItems(ctx context.Context, token string, folderID int64) ([]catalogclient.FolderItem, error)
	PublicFolders(ctx context.Context, ownerUID int64) ([]catalogclient.Folder, error)
	PublicFolder(ctx context.Context, folderID int64) (*catalogclient.Folder, error)
	PublicFolderItems(ctx context.Context, folderID int64) ([]catalogclient.FolderItem, error)
	CreateFolderKeyed(ctx context.Context, token string, in catalogclient.FolderWrite, idempotencyKey string) (*catalogclient.Folder, error)
	PatchFolder(ctx context.Context, token string, folderID int64, in catalogclient.FolderWrite) (*catalogclient.Folder, error)
	DeleteFolder(ctx context.Context, token string, folderID int64) error
	PutFolderItem(ctx context.Context, token string, folderID, workID int64) error
	DeleteFolderItem(ctx context.Context, token string, folderID, workID int64) error
	ModeratePatchFolder(ctx context.Context, token string, folderID int64, in catalogclient.FolderWrite) (*catalogclient.Folder, error)
	ModerateDeleteFolder(ctx context.Context, token string, folderID int64) error
	FolderDirectory(ctx context.Context, in catalogclient.DirectoryQuery) (*catalogclient.FolderPage, error)
	PatchFolderItem(ctx context.Context, token string, folderID, workID int64, in catalogclient.FolderItemPatch) (*catalogclient.FolderItem, error)
	MyFolderItem(ctx context.Context, token string, folderID, workID int64) (*catalogclient.FolderItem, error)
	FolderTags(ctx context.Context, limit int, includeNSFW bool) ([]catalogclient.FolderTagCount, error)
	CopyFolder(ctx context.Context, token string, folderID int64, name, idempotencyKey string) (*catalogclient.Folder, error)
	FollowedUpdates(ctx context.Context, token string) (int, error)
	MarkFollowedSeen(ctx context.Context, token string, folderID int64) error
	FolderProgress(ctx context.Context, token string, folderIDs []int64) ([]catalogclient.FolderProgress, error)
	ModeratePatchFolderItem(ctx context.Context, token string, folderID, workID int64, note string) (*catalogclient.FolderItem, error)
	FollowFolder(ctx context.Context, token string, folderID int64) (*catalogclient.Folder, error)
	UnfollowFolder(ctx context.Context, token string, folderID int64) error
	FollowedFolders(ctx context.Context, token, cursor string, limit int) (*catalogclient.FolderPage, error)
	FollowedAmong(ctx context.Context, token string, folderIDs []int64) (map[int64]bool, error)
	ReportFolder(ctx context.Context, token string, in catalogclient.FolderReport, idempotencyKey string) error
}

type Service struct {
	kernel.Kernel
	catalog     Catalog
	collections *collectionRepo.Store
	check       *gate.CheckService
	scan        *gate.ScanService
	popFlight   singleflight.Group
}

func New(k kernel.Kernel, catalog Catalog, collections *collectionRepo.Store,
	check *gate.CheckService, scan *gate.ScanService) *Service {
	return &Service{Kernel: k, catalog: catalog, collections: collections, check: check, scan: scan}
}
