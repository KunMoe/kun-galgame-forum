package apiv1

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
)

type WorkViewerPlaytime struct {
	Minutes   int     `json:"minutes" minimum:"0" doc:"Minutes the caller reported. 0 when they reported none or withdrew the report."`
	PlayState *string `json:"play_state" enum:"wish,doing,done_one_route,done_main,done_all,on_hold,dropped,done" maxLength:"14" doc:"The caller's play state as catalog records it: a rating's play_status, or done for a finished game with no completion recorded. null when they have none."`
}

type MyWork struct {
	Object   string         `json:"object" enum:"my_work" maxLength:"7" doc:"Type discriminant. Always my_work."`
	WorkID   repr.DecimalID `json:"work_id" doc:"Work id this entry is about."`
	HasLiked bool           `json:"has_liked" doc:"Whether the caller liked this work."`
	Library  *MyWorkLibrary `json:"library" doc:"The caller's collections and playtime for this work, read from catalog. null when catalog could not be read for this caller (a quota, an outage, or a token without folder:read): the state is unknown, not empty. Render the collect button and playtime as unknown, never as not collected."`
}

type MyWorkLibrary struct {
	CollectionIDs []repr.DecimalID    `json:"collection_ids" maxItems:"10000" doc:"The caller's collections holding this work, ascending. Empty array, never null: the work is collected when this is not empty."`
	Playtime      *WorkViewerPlaytime `json:"playtime" doc:"The caller's own playtime and play state. null when they have neither."`
}
