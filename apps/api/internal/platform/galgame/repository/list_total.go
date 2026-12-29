package repository

import (
	"fmt"
	"sync"
	"time"

	"kun-galgame-api/internal/platform/galgame/model"
)

// A list's total was counted again on every page view, 47 to 250 ms each and
// six million times by 2026-12-26, when the evening peak ran out of CPU.
const (
	listTotalTTL = time.Minute
	listTotalMax = 512
)

type listTotals struct {
	mu   sync.Mutex
	kept map[string]listTotal
}

type listTotal struct {
	n  int64
	at time.Time
}

// listTotalKey is empty for a filter that names works one by one: those lists
// are personal, and tens of thousands of ids make a poor key.
func listTotalKey(f model.GalgameListFilter) string {
	if f.RestrictIDs != nil || f.ExcludeIDs != nil {
		return ""
	}
	f.Page, f.Limit, f.SortField, f.SortOrder = 0, 0, "", ""
	return fmt.Sprintf("%+v", f)
}

func (c *listTotals) get(f model.GalgameListFilter, count func() (int64, error)) (int64, error) {
	key := listTotalKey(f)
	if key == "" {
		return count()
	}
	c.mu.Lock()
	hit, ok := c.kept[key]
	c.mu.Unlock()
	if ok && time.Since(hit.at) < listTotalTTL {
		return hit.n, nil
	}
	n, err := count()
	if err != nil {
		return 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.kept == nil || len(c.kept) >= listTotalMax {
		c.kept = make(map[string]listTotal)
	}
	c.kept[key] = listTotal{n: n, at: time.Now()}
	return n, nil
}
