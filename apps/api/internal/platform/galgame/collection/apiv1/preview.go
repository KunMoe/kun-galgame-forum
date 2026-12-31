package apiv1

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/pkg/catalogclient"

	"golang.org/x/sync/errgroup"
)

const previewCoversPerCollection = 4

type folderPreview struct {
	covers []repr.Image
	recent []repr.WorkRef
	cover  *repr.WorkRef
}

const previewFetchParallel = 8

// previewsOf hydrates every folder's preview works in one catalog read. One
// read per folder serialised the page behind the slowest of them: with the
// works face unreachable, /collection waited out a timeout per folder.
func (s *Service) previewsOf(ctx context.Context, folders []catalogclient.Folder, token string, includeNSFW bool) map[int64]folderPreview {
	out := make(map[int64]folderPreview, len(folders))
	if s.catalog == nil || s.Hydrator == nil || len(folders) == 0 {
		return out
	}
	idsOf := make([][]int, len(folders))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(previewFetchParallel)
	for i, f := range folders {
		if f.ItemCount == 0 {
			continue
		}
		if len(f.RecentWorkIDs) > 0 {
			ids := make([]int, 0, len(f.RecentWorkIDs))
			for _, id := range f.RecentWorkIDs {
				ids = append(ids, int(id))
			}
			idsOf[i] = ids
			continue
		}
		g.Go(func() error {
			ids, err := s.previewWorkIDs(gctx, token, f)
			if err != nil {
				slog.Warn("collection: preview items unreadable", "folder_id", f.ID, "upstream_status", kernel.UpstreamStatus(err), "err", err)
				return nil
			}
			idsOf[i] = ids
			return nil
		})
	}
	_ = g.Wait()
	seen := map[int]bool{}
	all := []int{}
	for _, f := range folders {
		if f.CoverWorkID > 0 && !seen[int(f.CoverWorkID)] {
			seen[int(f.CoverWorkID)] = true
			all = append(all, int(f.CoverWorkID))
		}
	}
	for _, ids := range idsOf {
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				all = append(all, id)
			}
		}
	}
	if len(all) == 0 {
		return out
	}
	// Hydrating under sfw made catalog omit NSFW preview items and the hydrator
	// log each one as "catalog did not render work"; on 2026-09-24 that noise
	// was misread as a counting bug (G6.1). The IsNSFW checks below are the gate.
	sums, p := s.Hydrator.ByIDs(ctx, all, true)
	if p != nil {
		slog.Warn("collection: preview hydrate failed", "folders", len(folders), "err", p)
		return out
	}
	byID := make(map[int]*workrepr.WorkSummary, len(sums))
	for i := range sums {
		if id, ok := repr.ParseID(sums[i].ID); ok {
			byID[id] = &sums[i]
		}
	}
	for i, f := range folders {
		pv := folderPreview{covers: []repr.Image{}, recent: []repr.WorkRef{}}
		if sum, ok := byID[int(f.CoverWorkID)]; ok && f.CoverWorkID > 0 && (includeNSFW || !sum.IsNSFW || sum.CoverSFW != nil) {
			ref := sum.WorkRef
			pv.cover = &ref
		}
		for _, id := range idsOf[i] {
			sum, ok := byID[id]
			if !ok || (!includeNSFW && sum.IsNSFW) {
				continue
			}
			if len(pv.recent) < previewCoversPerCollection {
				pv.recent = append(pv.recent, sum.WorkRef)
			}
			// Catalog leaves banner null when no cover is landscape. v1 read the
			// banner alone, so such works vanished from every preview with a WARN
			// a minute (2026-09-24); the legacy preview fell back to the portrait.
			art := sum.Banner
			if art == nil {
				art = sum.Cover
			}
			if art != nil && len(pv.covers) < previewCoversPerCollection {
				pv.covers = append(pv.covers, *art)
			}
		}
		out[f.ID] = pv
	}
	return out
}

// Only the ids are cached, never the art or the NSFW verdict: a cover can
// change without bumping the folder's updated_at, and the filter belongs to each
// reader. The hydrator's app-key read supplies the art every time.
func folderPreviewKey(folder catalogclient.Folder) string {
	return "kungal:folder-preview:v1:" + strconv.FormatInt(folder.ID, 10) + ":" + folder.UpdatedAt
}

func (s *Service) previewWorkIDs(ctx context.Context, token string, folder catalogclient.Folder) ([]int, error) {
	cacheable := s.Rdb != nil && folder.UpdatedAt != ""
	if cacheable {
		if raw, err := s.Rdb.Get(ctx, folderPreviewKey(folder)).Bytes(); err == nil {
			var ids []int
			if json.Unmarshal(raw, &ids) == nil {
				return ids, nil
			}
		}
	}
	items, err := s.catalog.FolderPreviewItems(ctx, token, folder.ID, previewCoversPerCollection)
	if err != nil {
		return nil, err
	}
	ids := make([]int, 0, len(items))
	for _, it := range items {
		ids = append(ids, int(it.WorkID))
	}
	if cacheable {
		if raw, err := json.Marshal(ids); err == nil {
			if err := s.Rdb.Set(ctx, folderPreviewKey(folder), raw, folderItemsCacheTTL).Err(); err != nil {
				slog.Warn("collection: preview cache write failed", "folder_id", folder.ID, "err", err)
			}
		}
	}
	return ids, nil
}
