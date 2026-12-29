package apiv1

import (
	"context"
	"log/slog"

	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/internal/platform/moemoepoint"
)

func (s *Service) firstAddSideEffects(ctx context.Context, userID, workID int) {
	if s.Store == nil || !s.Store.Ready() {
		return
	}
	ownerID, p := s.LocalCreator(ctx, workID)
	if p != nil {
		slog.Error("collection: membership stored but local bookkeeping failed", "work_id", workID, "user_id", userID, "err", p)
		return
	}
	preview := ""
	if s.Works != nil {
		rows, appErr := s.Works.CatalogRowsByWorkIDs(ctx, []int{workID}, "names", "all")
		if appErr == nil {
			if row, ok := rows[workID]; ok {
				preview = kernel.WorkNamePreview(ctx, &row)
			}
		}
	}
	var jobs []kernel.PendingAward
	txErr := s.Store.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		if err := tx.EnsureLocal(ctx, workID); err != nil {
			return err
		}
		if err := tx.AdjustFavoriteCounts(ctx, []int{workID}, 1); err != nil {
			return err
		}
		if ownerID <= 0 || ownerID == userID {
			return nil
		}
		if err := kernel.NotifyWork(ctx, tx.Conn(), "favorite", userID, ownerID, preview, workID); err != nil {
			return err
		}
		jobs = append(jobs, kernel.PendingAward{
			UserID: ownerID, Delta: 1, Reason: moemoepoint.ReasonLiked,
			Ref: moemoepoint.Ref("galgame", workID),
			Key: moemoepoint.KeyNonce(moemoepoint.ReasonLiked, moemoepoint.Ref("galgame", workID)),
		})
		return nil
	})
	if txErr != nil {
		slog.Error("collection: membership stored but local bookkeeping failed",
			"work_id", workID, "user_id", userID, "err", txErr)
		return
	}
	s.FlushAwards(jobs)
}

func (s *Service) lastRemoveSideEffects(ctx context.Context, userID, workID int) {
	if s.Store == nil || !s.Store.Ready() {
		return
	}
	ownerID, p := s.LocalCreator(ctx, workID)
	if p != nil {
		slog.Error("collection: membership stored but local bookkeeping failed", "work_id", workID, "user_id", userID, "err", p)
		return
	}
	var jobs []kernel.PendingAward
	txErr := s.Store.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		if err := tx.AdjustFavoriteCounts(ctx, []int{workID}, -1); err != nil {
			return err
		}
		if ownerID <= 0 || ownerID == userID {
			return nil
		}
		jobs = append(jobs, kernel.PendingAward{
			UserID: ownerID, Delta: -1, Reason: moemoepoint.ReasonLiked,
			Ref: moemoepoint.Ref("galgame", workID),
			Key: moemoepoint.KeyNonce(moemoepoint.ReasonLiked, moemoepoint.Ref("galgame", workID)),
		})
		return nil
	})
	if txErr != nil {
		slog.Error("collection: membership stored but local bookkeeping failed",
			"work_id", workID, "user_id", userID, "err", txErr)
		return
	}
	s.FlushAwards(jobs)
}

func (s *Service) folderDeleteSideEffects(ctx context.Context, orphaned []int) {
	if s.Store == nil || !s.Store.Ready() || len(orphaned) == 0 {
		return
	}
	if err := s.Store.InTx(ctx, func(tx *repository.Tx) error {
		return tx.AdjustFavoriteCounts(ctx, orphaned, -1)
	}); err != nil {
		slog.Error("collection: folder deleted but local favourite counts failed", "err", err)
	}
}

func (s *Service) worksLeavingTheLibrary(ctx context.Context, token string, folderID int64) ([]int, error) {
	items, err := s.catalog.MyFolderItems(ctx, token, folderID)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	ids := make([]int64, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.WorkID)
	}
	holdings, err := s.catalog.MyFolderHoldings(ctx, token, ids)
	if err != nil {
		return nil, err
	}
	elsewhere := map[int64]bool{}
	for _, h := range holdings {
		for _, id := range h.FolderIDs {
			if id != folderID {
				elsewhere[h.WorkID] = true
				break
			}
		}
	}
	out := []int{}
	for _, it := range items {
		if !elsewhere[it.WorkID] {
			out = append(out, int(it.WorkID))
		}
	}
	return out, nil
}
