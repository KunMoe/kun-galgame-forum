// Package sitetime is the zone the site counts its days in.
package sitetime

import (
	"log/slog"
	"sync"
	"time"
	_ "time/tzdata"
)

// Zone is also the database session's, so CURRENT_DATE and every ::date in the
// queries cut a day at Beijing midnight.
const Zone = "Asia/Shanghai"

var Location = sync.OnceValue(func() *time.Location {
	loc, err := time.LoadLocation(Zone)
	if err != nil {
		slog.Error("加载站点时区失败, 回退到进程本地时区", "tz", Zone, "error", err)
		return time.Local
	}
	return loc
})
