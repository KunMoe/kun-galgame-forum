package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"kun-galgame-api/internal/platform/galgame/resource/repository/sqlcgen"
)

type Deletion struct {
	sqlcgen.GalgameResourceDeletion
	Snapshot Snapshot
}

type Snapshot struct {
	Type    string    `json:"type"`
	Title   string    `json:"title"`
	Size    string    `json:"size"`
	Note    string    `json:"note"`
	Created time.Time `json:"created"`
	Links   []string  `json:"links"`
}

func (s *Store) ListDeletions(ctx context.Context, uploaderID, workID, offset, limit int) ([]Deletion, int64, error) {
	uploaderID, workID = max(uploaderID, 0), max(workID, 0)
	total, err := s.q.CountDeletions(ctx, sqlcgen.CountDeletionsParams{UploaderID: uploaderID, WorkID: workID})
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.q.ListDeletions(ctx, sqlcgen.ListDeletionsParams{UploaderID: uploaderID, WorkID: workID, PageLimit: limit, PageOffset: offset})
	if err != nil {
		return nil, 0, err
	}
	out := make([]Deletion, len(rows))
	for i, row := range rows {
		out[i].GalgameResourceDeletion = row
		if err := json.Unmarshal(row.Snapshot, &out[i].Snapshot); err != nil {
			return nil, 0, fmt.Errorf("resource deletion %d: %w", row.ID, err)
		}
	}
	return out, total, nil
}
