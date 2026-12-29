package apiv1

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"kun-galgame-api/internal/platform/galgame/client"
	collectionRepo "kun-galgame-api/internal/platform/galgame/collection/repository"
	"kun-galgame-api/pkg/catalogclient"
)

func (s *Service) feedReady() bool {
	return s.collections != nil
}

func (s *Service) feedCollectionCreated(ctx context.Context, folder catalogclient.Folder, userID int) {
	if !s.feedReady() || folder.Visibility != catalogclient.FolderVisibilityPublic {
		return
	}
	if err := s.collections.UpsertFeed(ctx, collectionRepo.FeedEntry{
		Type: collectionRepo.FeedCollectionCreation, FolderID: folder.ID, UserID: userID, Content: folder.Name, At: time.Now(),
	}); err != nil {
		slog.Warn("collection: feed write failed", "folder_id", folder.ID, "err", err)
	}
}

// One row per folder: a run of additions moves it to the top instead of
// filling the tab with one row per work.
func (s *Service) feedCollectionWorkAdded(ctx context.Context, folderID int64, userID, workID int, work *client.CatalogWorkListItem) {
	if !s.feedReady() || s.catalog == nil {
		return
	}
	folder, err := s.catalog.PublicFolder(ctx, folderID)
	if errors.Is(err, catalogclient.ErrNotFound) {
		return
	}
	if err != nil {
		slog.Warn("collection: feed folder unreadable", "folder_id", folderID, "err", err)
		return
	}
	if folder.Visibility != catalogclient.FolderVisibilityPublic {
		return
	}
	nsfw := folder.ContentRating == "r18" || workNSFW(work)
	if err := s.collections.UpsertFeed(ctx, collectionRepo.FeedEntry{
		Type: collectionRepo.FeedCollectionWorkAddition, FolderID: folderID, UserID: userID, WorkID: workID,
		Content: folder.Name, NSFW: nsfw, At: time.Now(),
	}); err != nil {
		slog.Warn("collection: feed write failed", "folder_id", folderID, "err", err)
	}
}

func (s *Service) feedCollectionWithdrawn(ctx context.Context, folderID int64) {
	if !s.feedReady() {
		return
	}
	if err := s.collections.DeleteFeed(ctx, folderID); err != nil {
		slog.Warn("collection: feed withdraw failed", "folder_id", folderID, "err", err)
	}
}
