package apiv1

import (
	"context"
	"log/slog"
	"sort"
	"time"
	"unicode/utf8"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/platform/galgame/collectionrepr"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
)

func parseCollectionID(raw string) (int64, bool) {
	n, ok := kernel.ParseWorkID(raw)
	if !ok {
		return 0, false
	}
	return int64(n), true
}

func folderTime(raw string, folderID int64, field string) (repr.DateTime, bool) {
	if raw == "" {
		slog.Warn("collection: timestamp unparseable, row dropped", "folder_id", folderID, "field", field, "value", raw)
		return "", false
	}
	for _, layout := range []string{time.RFC3339, time.RFC3339Nano} {
		if t, err := time.Parse(layout, raw); err == nil {
			return repr.Timestamp(t), true
		}
	}
	slog.Warn("collection: timestamp unparseable, row dropped", "folder_id", folderID, "field", field, "value", raw)
	return "", false
}

func folderVisibility(raw string, folderID int64) (string, bool) {
	switch raw {
	case catalogclient.FolderVisibilityPrivate, catalogclient.FolderVisibilityUnlisted, catalogclient.FolderVisibilityPublic:
		return raw, true
	case "":
		return catalogclient.FolderVisibilityPrivate, true
	default:
		slog.Warn("collection: unknown visibility, row dropped", "folder_id", folderID, "visibility", raw)
		return "", false
	}
}

type viewerState struct {
	hasWork   bool
	following bool
	newItems  int
}

func (s *Service) collectionViewer(user *middleware.UserInfo, folder catalogclient.Folder, vs viewerState) *collectionrepr.CollectionViewer {
	if user == nil {
		return nil
	}
	ownerID := int(folder.OwnerUID)
	isOwner := user.ID == ownerID
	return &collectionrepr.CollectionViewer{
		IsOwner:      isOwner,
		CanEdit:      isOwner || user.Can(perm.CollectionEditAny),
		CanDelete:    (isOwner && !folder.IsDefault) || (!isOwner && user.Can(perm.CollectionDeleteAny)),
		HasWork:      vs.hasWork,
		IsFollowing:  vs.following && !isOwner,
		NewItemCount: min(max(vs.newItems, 0), 100),
	}
}

func folderContentRating(folder catalogclient.Folder) string {
	switch folder.ContentRating {
	case "all_ages", "sensitive", "r18":
		return folder.ContentRating
	case "":
		return "all_ages"
	default:
		slog.Warn("collection: unknown content_rating read as r18", "folder_id", folder.ID, "content_rating", folder.ContentRating)
		return "r18"
	}
}

func (s *Service) toCollection(ctx context.Context, folder catalogclient.Folder, user *middleware.UserInfo, vs viewerState, pv folderPreview, views int) (*Collection, bool, *problem.Problem) {
	vis, ok := folderVisibility(folder.Visibility, folder.ID)
	if !ok {
		return nil, false, nil
	}
	created, ok := folderTime(folder.CreatedAt, folder.ID, "created_at")
	if !ok {
		return nil, false, nil
	}
	updated, ok := folderTime(folder.UpdatedAt, folder.ID, "updated_at")
	if !ok {
		return nil, false, nil
	}
	owner, renderable, p := s.LookupOwner(ctx, folder.OwnerUID)
	if p != nil {
		return nil, false, p
	}
	isOwner := user != nil && user.ID == int(folder.OwnerUID)
	if !renderable && !isOwner {
		return nil, false, nil
	}
	var ownerRef repr.UserRef
	if renderable {
		ownerRef = repr.NewUserRef(s.Cdn, owner)
	} else {
		ownerRef = repr.DeletedUserRef(int(folder.OwnerUID))
	}
	title := truncateFolderText(folder, "name", folder.Name, 100)
	desc := truncateFolderText(folder, "description", folder.Description, 500)
	covers, recent := pv.covers, pv.recent
	if covers == nil {
		covers = []repr.Image{}
	}
	if recent == nil {
		recent = []repr.WorkRef{}
	}
	col := Collection{
		Object: "collection", ID: repr.ID(int(folder.ID)), Title: title, Description: desc,
		Visibility: vis, IsDefault: folder.IsDefault, ItemCount: max(folder.ItemCount, 0),
		FollowerCount: new(max(folder.FollowerCount, 0)), ContentRating: folderContentRating(folder),
		ViewCount: max(views, 0), Tags: collectionTags(folder.Tags), CoverWork: pv.cover,
		CopiedFromCollectionID: copiedFromID(folder),
		Owner:                  ownerRef, PreviewCovers: covers, RecentWorks: recent,
		CreatedAt: created, UpdatedAt: updated, Viewer: s.collectionViewer(user, folder, vs),
	}
	return &col, true, nil
}

func (s *Service) toSummary(ctx context.Context, folder catalogclient.Folder, user *middleware.UserInfo, vs viewerState, pv folderPreview, views int) (*collectionrepr.CollectionSummary, bool, *problem.Problem) {
	col, ok, p := s.toCollection(ctx, folder, user, vs, pv, views)
	if p != nil || !ok {
		return nil, ok, p
	}
	sum := collectionrepr.CollectionSummary{
		Object: col.Object, ID: col.ID, Title: col.Title, Description: col.Description,
		Visibility: col.Visibility, IsDefault: col.IsDefault, ItemCount: col.ItemCount,
		FollowerCount: col.FollowerCount, ContentRating: col.ContentRating, ViewCount: col.ViewCount,
		Tags: col.Tags, CoverWork: col.CoverWork, CopiedFromCollectionID: col.CopiedFromCollectionID,
		Owner: col.Owner, PreviewCovers: col.PreviewCovers, RecentWorks: col.RecentWorks,
		CreatedAt: col.CreatedAt, UpdatedAt: col.UpdatedAt, Viewer: col.Viewer,
	}
	return &sum, true, nil
}

func (s *Service) summariesOf(ctx context.Context, folders []catalogclient.Folder, user *middleware.UserInfo, token string, vsOf func(catalogclient.Folder) viewerState, includeNSFW bool) ([]collectionrepr.CollectionSummary, *problem.Problem) {
	owners := make([]int, 0, len(folders))
	ids := make([]int64, 0, len(folders))
	for _, f := range folders {
		owners = append(owners, int(f.OwnerUID))
		ids = append(ids, f.ID)
	}
	if _, p := s.LookupUserRefs(ctx, owners); p != nil {
		return nil, p
	}
	previews := s.previewsOf(ctx, folders, token, includeNSFW)
	views := s.collectionViews(ctx, ids)
	items := make([]collectionrepr.CollectionSummary, 0, len(folders))
	for _, f := range folders {
		sum, ok, p := s.toSummary(ctx, f, user, vsOf(f), previews[f.ID], views[f.ID])
		if p != nil {
			return nil, p
		}
		if ok {
			items = append(items, *sum)
		}
	}
	return items, nil
}

func (s *Service) collectionOf(ctx context.Context, folder catalogclient.Folder, user *middleware.UserInfo, token string, vs viewerState, includeNSFW bool, views int) (*Collection, bool, *problem.Problem) {
	pv := s.previewsOf(ctx, []catalogclient.Folder{folder}, token, includeNSFW)[folder.ID]
	return s.toCollection(ctx, folder, user, vs, pv, views)
}

func (s *Service) collectionViews(ctx context.Context, ids []int64) map[int64]int {
	if s.Store == nil || !s.Store.Ready() {
		return map[int64]int{}
	}
	views, err := s.collections.Views(ctx, ids)
	if err != nil {
		slog.Warn("collection: view counts unreadable", "err", err)
		return map[int64]int{}
	}
	return views
}

func sortFolders(folders []catalogclient.Folder) {
	sort.SliceStable(folders, func(i, j int) bool {
		if folders[i].IsDefault != folders[j].IsDefault {
			return folders[i].IsDefault
		}
		if folders[i].UpdatedAt != folders[j].UpdatedAt {
			return folders[i].UpdatedAt > folders[j].UpdatedAt
		}
		return folders[i].ID > folders[j].ID
	})
}

func pageOfFolders(folders []catalogclient.Folder, page, limit int) []catalogclient.Folder {
	start := (page - 1) * limit
	if start >= len(folders) {
		return nil
	}
	end := start + limit
	if end > len(folders) {
		end = len(folders)
	}
	return folders[start:end]
}

func truncateFolderText(folder catalogclient.Folder, field, v string, max int) string {
	if utf8.RuneCountInString(v) <= max {
		return v
	}
	slog.Warn("catalog folder text longer than the v1 schema; truncated",
		"folder_id", folder.ID, "field", field, "runes", utf8.RuneCountInString(v), "max", max)
	return string([]rune(v)[:max])
}

func collectionTags(tags []string) []collectionrepr.CollectionTag {
	out := make([]collectionrepr.CollectionTag, 0, len(tags))
	for _, t := range tags {
		out = append(out, collectionrepr.CollectionTag(t))
	}
	return out
}

func copiedFromID(folder catalogclient.Folder) *repr.DecimalID {
	if folder.CopiedFromID <= 0 {
		return nil
	}
	return new(repr.ID(int(folder.CopiedFromID)))
}

func (s *Service) collectionSource(ctx context.Context, folder catalogclient.Folder) *CollectionSource {
	if folder.CopiedFromID <= 0 {
		return nil
	}
	src, err := s.catalog.PublicFolder(ctx, folder.CopiedFromID)
	if err != nil {
		if kernel.UpstreamStatus(err) != "404" {
			slog.Warn("collection: copy source unreadable", "folder_id", folder.ID, "source_id", folder.CopiedFromID, "err", err)
		}
		return nil
	}
	return &CollectionSource{
		Object: "collection_source", ID: repr.ID(int(src.ID)),
		Title: truncateFolderText(*src, "name", src.Name, 100),
	}
}
