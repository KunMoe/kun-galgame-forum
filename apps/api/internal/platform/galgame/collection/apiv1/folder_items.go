package apiv1

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/problem"
)

const folderItemsCacheTTL = 6 * time.Hour

type cachedFolderItem struct {
	WorkID    int64  `json:"w"`
	CreatedAt string `json:"c"`
	Position  int64  `json:"p"`
	Note      string `json:"n"`
}

// Catalog bumps a folder's updated_at on every item add and remove, so the key
// goes stale by itself.
func folderItemsCacheKey(folder *catalogclient.Folder) string {
	return "kungal:folder-items:v3:" + strconv.FormatInt(folder.ID, 10) + ":" + folder.UpdatedAt
}

func (s *Service) loadFolderItems(ctx context.Context, folder *catalogclient.Folder, token string) ([]catalogclient.FolderItem, error) {
	if folder == nil || folder.ItemCount == 0 {
		return []catalogclient.FolderItem{}, nil
	}
	if items, ok := s.cachedFolderItems(ctx, folder); ok {
		return items, nil
	}
	var (
		items []catalogclient.FolderItem
		err   error
	)
	if token != "" {
		items, err = s.catalog.MyFolderItems(ctx, token, folder.ID)
	} else {
		items, err = s.catalog.PublicFolderItems(ctx, folder.ID)
	}
	if err != nil {
		return nil, err
	}
	s.storeFolderItems(ctx, folder, items)
	return items, nil
}

func (s *Service) cachedFolderItems(ctx context.Context, folder *catalogclient.Folder) ([]catalogclient.FolderItem, bool) {
	if s.Rdb == nil {
		return nil, false
	}
	raw, err := s.Rdb.Get(ctx, folderItemsCacheKey(folder)).Bytes()
	if err != nil {
		return nil, false
	}
	var rows []cachedFolderItem
	if json.Unmarshal(raw, &rows) != nil {
		return nil, false
	}
	items := make([]catalogclient.FolderItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, catalogclient.FolderItem{FolderID: folder.ID, WorkID: row.WorkID, CreatedAt: row.CreatedAt, Position: row.Position, Note: row.Note})
	}
	return items, true
}

func (s *Service) storeFolderItems(ctx context.Context, folder *catalogclient.Folder, items []catalogclient.FolderItem) {
	if s.Rdb == nil {
		return
	}
	rows := make([]cachedFolderItem, 0, len(items))
	for _, it := range items {
		rows = append(rows, cachedFolderItem{WorkID: it.WorkID, CreatedAt: it.CreatedAt, Position: it.Position, Note: it.Note})
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		return
	}
	if err := s.Rdb.Set(ctx, folderItemsCacheKey(folder), raw, folderItemsCacheTTL).Err(); err != nil {
		slog.Warn("collection: folder items cache write failed", "folder_id", folder.ID, "err", err)
	}
}

func workNSFW(it *client.CatalogWorkListItem) bool {
	if it == nil {
		return false
	}
	return client.CatalogItemToBrief(context.Background(), it).ContentLimit == "nsfw"
}

const folderPopulationTTL = 10 * time.Minute

func folderPopulationKey(folder *catalogclient.Folder, includeNSFW bool) string {
	return "kungal:folder-population:v2:" + strconv.FormatInt(folder.ID, 10) + ":" + folder.UpdatedAt + ":" + workrepr.ContentLimit(includeNSFW)
}

// Catalog's folder item list carries no content gate, so counting what a reader
// may page through means reading every work in the folder.
type folderMember struct {
	WorkID   int    `json:"w"`
	Released string `json:"r"`
}

func (s *Service) folderPopulation(ctx context.Context, folder *catalogclient.Folder, items []catalogclient.FolderItem, includeNSFW bool) ([]folderMember, *problem.Problem) {
	key := folderPopulationKey(folder, includeNSFW)
	if s.Rdb != nil {
		if raw, err := s.Rdb.Get(ctx, key).Bytes(); err == nil {
			var cached []folderMember
			if json.Unmarshal(raw, &cached) == nil {
				return cached, nil
			}
		}
	}
	shared, err, _ := s.popFlight.Do(key, func() (any, error) {
		bctx := context.WithoutCancel(ctx)
		population, p := s.buildFolderPopulation(bctx, folder, items, includeNSFW)
		if p != nil {
			return nil, p
		}
		if s.Rdb != nil {
			if raw, mErr := json.Marshal(population); mErr == nil {
				if sErr := s.Rdb.Set(bctx, key, raw, folderPopulationTTL).Err(); sErr != nil {
					slog.Warn("collection: folder population cache write failed", "folder_id", folder.ID, "err", sErr)
				}
			}
		}
		return population, nil
	})
	if err != nil {
		var p *problem.Problem
		if errors.As(err, &p) {
			return nil, p
		}
		return nil, problem.Unavailable(err)
	}
	return shared.([]folderMember), nil
}

func (s *Service) buildFolderPopulation(ctx context.Context, folder *catalogclient.Folder, items []catalogclient.FolderItem, includeNSFW bool) ([]folderMember, *problem.Problem) {
	ids := make([]int, 0, len(items))
	for _, it := range items {
		ids = append(ids, int(it.WorkID))
	}
	rows, appErr := s.Works.CatalogRowsByWorkIDs(ctx, ids, workrepr.RowInclude, workrepr.ContentLimit(includeNSFW))
	if appErr != nil {
		return nil, kernel.CatalogUnavailable(appErr)
	}
	population := make([]folderMember, 0, len(ids))
	for _, id := range ids {
		row, ok := rows[id]
		if !ok {
			if includeNSFW {
				slog.Warn("collection: catalog did not render work, dropped", "work_id", id, "folder_id", folder.ID)
			}
			continue
		}
		if !client.CatalogItemRenderable(&row) {
			slog.Warn("collection: catalog row not renderable, dropped", "work_id", id, "folder_id", folder.ID)
			continue
		}
		if !includeNSFW && workNSFW(&row) {
			continue
		}
		member := folderMember{WorkID: id}
		if row.ReleaseDate != nil {
			member.Released = *row.ReleaseDate
		}
		population = append(population, member)
	}
	return population, nil
}
