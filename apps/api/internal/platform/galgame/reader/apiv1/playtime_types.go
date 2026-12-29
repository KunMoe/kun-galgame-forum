package apiv1

import (
	"bytes"
	"encoding/json"

	"kun-galgame-api/internal/platform/galgame/workrepr"

	"github.com/danielgtaylor/huma/v2"
)

type WorkPlaytime struct {
	Object      string               `json:"object" enum:"work_playtime" maxLength:"13" doc:"Type discriminant. Always work_playtime."`
	WorkSummary workrepr.WorkSummary `json:"work_summary" doc:"The work this playtime is about."`
	Minutes     int                  `json:"minutes" minimum:"0" doc:"Minutes across clients, taking MAX. Values below 10 are returned as 0."`
	PlayState   *string              `json:"play_state" enum:"wish,doing,done_one_route,done_main,done_all,on_hold,dropped,done" maxLength:"14" doc:"The caller's play state as catalog records it. null when they have none."`
	ClientCount int                  `json:"client_count" minimum:"0" doc:"(work, client) rows scanned for this work."`
}

type WorkPlaytimeList struct {
	Object            string         `json:"object" enum:"list" maxLength:"4" doc:"Type discriminant. Always list."`
	Items             []WorkPlaytime `json:"items" doc:"Members of this page. Empty array, never null."`
	Total             int            `json:"total" minimum:"0" doc:"Members matching the filters, under the same predicate as items."`
	TotalRelation     string         `json:"total_relation" enum:"eq,gte" maxLength:"3" doc:"eq when total is exact, gte when the source could only count a lower bound and there are at least that many."`
	TotalMinutes      int            `json:"total_minutes" minimum:"0" doc:"Sum of minutes on the same predicate as items."`
	FinishedWorkCount int            `json:"finished_work_count" minimum:"0" doc:"Works on this predicate whose play_state is done_one_route, done_main or done_all."`
	IsTruncated       bool           `json:"is_truncated" doc:"Whether the upstream sweep stopped at the 10×100 cap."`
}

type optionalPlayState struct {
	set   bool
	null  bool
	value string
}

func (o *optionalPlayState) UnmarshalJSON(b []byte) error {
	o.set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.null = true
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	o.value = s
	return nil
}

func (optionalPlayState) Schema(huma.Registry) *huma.Schema {
	n := 14
	return &huma.Schema{
		Type:      huma.TypeString,
		Enum:      []any{"wish", "doing", "done_one_route", "done_main", "done_all", "on_hold", "dropped", "done"},
		MaxLength: &n,
		Nullable:  true,
		Description: "The caller's play state as catalog records it: a rating's play_status, or done for a finished game with no completion recorded, which a write accepts back unchanged. " +
			"null clears the work-state. Omitted leaves it unchanged.",
	}
}
