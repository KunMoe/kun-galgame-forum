package push

import (
	"testing"

	"kun-galgame-api/internal/infrastructure/database/testdb"
	pushRepo "kun-galgame-api/internal/platform/activity/push/repository"
)

func TestSentRowsNeverMoveBackToAnOlderRevision(t *testing.T) {
	db := testdb.Open(t)
	const source = 960209901
	key := Key{Type: "TOPIC_CREATION", SourceID: source}
	anchor := presentationKey{Kind: 2, ID: "resource:960209901"}
	clean := func() {
		testdb.Exec(t, db, `DELETE FROM activity_push_sent WHERE type = $1 AND source_id = $2`, key.Type, key.SourceID)
		testdb.Exec(t, db, `DELETE FROM anchor_presentation_sent WHERE anchor_kind = $1 AND anchor_id = $2`, anchor.Kind, anchor.ID)
	}
	clean()
	t.Cleanup(clean)

	type row struct {
		Revision int64
		Removed  bool
	}
	outbox := pushRepo.NewStore(db)
	writers := []struct {
		name  string
		write func(rev int64, removed bool) error
		read  string
		args  []any
	}{
		{"activity", func(rev int64, removed bool) error { return outbox.SaveSent(t.Context(), key, 7, rev, removed) },
			`SELECT revision, removed FROM activity_push_sent WHERE type = $1 AND source_id = $2`, []any{key.Type, key.SourceID}},
		{"presentation", func(rev int64, removed bool) error { return outbox.SaveSentAnchor(t.Context(), anchor, rev, removed) },
			`SELECT revision, removed FROM anchor_presentation_sent WHERE anchor_kind = $1 AND anchor_id = $2`, []any{anchor.Kind, anchor.ID}},
	}
	for _, w := range writers {
		for _, step := range []struct {
			rev     int64
			removed bool
			want    row
		}{
			{200, false, row{200, false}},
			{100, true, row{200, false}},
			{300, true, row{300, true}},
		} {
			if err := w.write(step.rev, step.removed); err != nil {
				t.Fatal(err)
			}
			var got row
			testdb.Read(t, db, &got, w.read, w.args...)
			if got != step.want {
				t.Fatalf("%s sent after writing revision %d = %+v, want %+v", w.name, step.rev, got, step.want)
			}
		}
	}
}
