package relocation

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"testing"

	"kun-galgame-api/internal/infrastructure/database/testdb"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	workEnglish  = 2_000_340_001
	workJapanese = 2_000_340_002
	workChinese  = 2_000_340_003
	workUnsynced = 2_000_340_004
	workKorean   = 2_000_340_005

	resEnglishA = 2_000_340_101
	resEnglishB = 2_000_340_102
	resJapanese = 2_000_340_103
	resChinese  = 2_000_340_104
	resUnsynced = 2_000_340_105
	resKorean   = 2_000_340_106

	uploader = 940_340_001
	liker    = 940_340_002
)

func seed(t *testing.T) (*pgxpool.Pool, *Store) {
	t.Helper()
	db := testdb.Open(t)
	cleanup := func() {
		testdb.Exec(t, db, "DELETE FROM galgame_resource WHERE id BETWEEN $1 AND $2", resEnglishA, resKorean)
		testdb.Exec(t, db, "DELETE FROM galgame_resource_relocation WHERE resource_id BETWEEN $1 AND $2", resEnglishA, resKorean)
		testdb.Exec(t, db, "DELETE FROM galgame WHERE id BETWEEN $1 AND $2", workEnglish, workKorean)
	}
	cleanup()
	t.Cleanup(cleanup)

	must := func(q string, args ...any) {
		t.Helper()
		testdb.Exec(t, db, q, args...)
	}
	must(`INSERT INTO galgame (id, published, content_limit, resource_count, original_language, created, updated) VALUES
		($1, true, 'sfw', 2, 'en', now(), now()), ($2, true, 'sfw', 1, 'ja', now(), now()),
		($3, true, 'sfw', 1, 'zh-Hans', now(), now()), ($4, true, 'sfw', 1, NULL, now(), now()),
		($5, true, 'sfw', 1, 'ko', now(), now())`, workEnglish, workJapanese, workChinese, workUnsynced, workKorean)
	for res, work := range map[int]int{
		resEnglishA: workEnglish, resEnglishB: workEnglish, resJapanese: workJapanese,
		resChinese: workChinese, resUnsynced: workUnsynced, resKorean: workKorean,
	} {
		must(`INSERT INTO galgame_resource (id, work_id, user_id, type, size, code, password, note, download, view,
				languages, platforms, runtimes, updated)
			VALUES ($1, $2, $3, 'game', '1.2GB', 'c0de', 'pass', 'a note', 7, 9,
				'["zh-cn"]', '["win"]', '["native-win"]', now())`, res, work, uploader)
	}
	must(`INSERT INTO galgame_resource_link (galgame_resource_id, url, updated) VALUES
		($1, 'https://pan.example/second', now()), ($2, 'https://pan.example/first 提取码: ab12', now())`, resEnglishA, resEnglishA)
	must(`INSERT INTO galgame_resource_like (galgame_resource_id, user_id, updated) VALUES ($1, $2, now())`, resEnglishA, liker)
	return db, NewStore(db)
}

func count(t *testing.T, db *pgxpool.Pool, q string, args ...any) int {
	t.Helper()
	var n int
	testdb.Read(t, db, &n, q, args...)
	return n
}

func TestSnapshotTakesOnlyWorksWhoseOriginalLanguageIsNeitherJaNorZh(t *testing.T) {
	db, store := seed(t)
	if _, err := store.Snapshot(t.Context(), Selection{Exclude: []int{workKorean}}); err != nil {
		t.Fatal(err)
	}
	var ids []int
	testdb.Read(t, db, &ids, `SELECT resource_id FROM galgame_resource_relocation WHERE resource_id BETWEEN $1 AND $2 ORDER BY 1`,
		resEnglishA, resKorean)
	if len(ids) != 2 || ids[0] != resEnglishA || ids[1] != resEnglishB {
		t.Fatalf("snapshots = %v, want the two English-original resources: ja, zh, an unsynced work and an excluded work stay", ids)
	}

	works, err := store.CandidateWorks(t.Context(), Selection{})
	if err != nil {
		t.Fatal(err)
	}
	found := map[int]string{}
	for _, w := range works {
		if w.WorkID >= workEnglish && w.WorkID <= workKorean {
			found[w.WorkID] = w.Language
		}
	}
	if len(found) != 2 || found[workEnglish] != "en" || found[workKorean] != "ko" {
		t.Errorf("candidate works = %v, want en and ko", found)
	}
}

func TestSnapshotTakesIncludedWorksWhateverTheirLanguage(t *testing.T) {
	db, store := seed(t)
	sel := Selection{Include: []int{workJapanese, workUnsynced, workKorean}, Exclude: []int{workKorean}}
	if _, err := store.Snapshot(t.Context(), sel); err != nil {
		t.Fatal(err)
	}
	var ids []int
	testdb.Read(t, db, &ids, `SELECT resource_id FROM galgame_resource_relocation WHERE resource_id BETWEEN $1 AND $2 ORDER BY 1`,
		resEnglishA, resKorean)
	want := []int{resEnglishA, resEnglishB, resJapanese, resUnsynced}
	if !slices.Equal(ids, want) {
		t.Fatalf("snapshots = %v, want %v: the away works plus the included ones, less the excluded", ids, want)
	}

	works, err := store.CandidateWorks(t.Context(), sel)
	if err != nil {
		t.Fatal(err)
	}
	found := map[int]string{}
	for _, w := range works {
		if w.WorkID >= workEnglish && w.WorkID <= workKorean {
			found[w.WorkID] = w.Language
		}
	}
	if len(found) != 3 || found[workJapanese] != "ja" || found[workUnsynced] != "" {
		t.Errorf("candidate works = %v, want en, ja and the unsynced one", found)
	}
}

func TestWorksWithResourcesTalliesEachWork(t *testing.T) {
	_, store := seed(t)
	rows, err := store.WorksWithResources(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.WorkID == workEnglish && (r.Resources != 2 || r.Uploaders != 1 || r.LastUpload == "") {
			t.Errorf("english work tally = %+v, want 2 resources by 1 uploader", r)
		}
	}
}

func TestSnapshotPayloadIsLetMoesImportLine(t *testing.T) {
	_, store := seed(t)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	rows, err := store.Unpushed(t.Context(), 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	var line struct {
		ForumID   int      `json:"forum_id"`
		WorkID    int      `json:"work_id"`
		UserID    int      `json:"user_id"`
		Type      string   `json:"type"`
		Size      string   `json:"size"`
		Note      string   `json:"note"`
		Code      string   `json:"code"`
		Password  string   `json:"password"`
		Status    *int     `json:"status"`
		Download  int      `json:"download"`
		View      int      `json:"view"`
		Created   string   `json:"created"`
		Languages []string `json:"languages"`
		Links     []struct {
			URL string `json:"url"`
		} `json:"links"`
		Likes []struct {
			UserID int `json:"user_id"`
		} `json:"likes"`
	}
	for _, row := range rows {
		if row.ResourceID == resEnglishA {
			if err := json.Unmarshal(row.Payload, &line); err != nil {
				t.Fatal(err)
			}
		}
	}
	if line.ForumID != resEnglishA || line.WorkID != workEnglish || line.UserID != uploader || line.Type != "game" ||
		line.Size != "1.2GB" || line.Note != "a note" || line.Code != "c0de" || line.Password != "pass" ||
		line.Status == nil || line.Download != 7 || line.View != 9 || line.Created == "" ||
		len(line.Languages) != 1 || line.Languages[0] != "zh-cn" {
		t.Fatalf("line = %+v", line)
	}
	if len(line.Links) != 2 || line.Links[0].URL != "https://pan.example/second" || line.Links[1].URL != "https://pan.example/first 提取码: ab12" {
		t.Errorf("links = %+v, want both in link-id order with the raw url", line.Links)
	}
	if len(line.Likes) != 1 || line.Likes[0].UserID != liker {
		t.Errorf("likes = %+v", line.Likes)
	}
}

func TestSnapshotKeepsThePayloadLetMoeWasSent(t *testing.T) {
	db, store := seed(t)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishA, 501, true); err != nil {
		t.Fatal(err)
	}
	testdb.Exec(t, db, `UPDATE galgame_resource SET note = 'edited' WHERE id IN ($1, $2)`, resEnglishA, resEnglishB)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	notes := map[int]string{}
	var rows []struct {
		ResourceID int
		Note       string
	}
	testdb.Read(t, db, &rows, `SELECT resource_id, payload->>'note' AS note FROM galgame_resource_relocation WHERE resource_id IN ($1, $2)`,
		resEnglishA, resEnglishB)
	for _, r := range rows {
		notes[r.ResourceID] = r.Note
	}
	if notes[resEnglishA] != "a note" || notes[resEnglishB] != "edited" {
		t.Errorf("notes = %v, want the pushed one frozen and the unpushed one refreshed", notes)
	}
}

func TestRetireDeletesOnlyWhatLetMoeConfirmed(t *testing.T) {
	db, store := seed(t)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	if ids, _ := store.Retirable(t.Context()); len(ids) != 0 {
		t.Fatalf("retirable before any receipt = %v", ids)
	}
	if err := store.Retire(t.Context(), resEnglishA); !errors.Is(err, ErrChanged) {
		t.Fatalf("retire without a receipt = %v, want a refusal", err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishA, 501, true); err != nil {
		t.Fatal(err)
	}
	testdb.Exec(t, db, `UPDATE galgame_resource SET download = download + 50, view = view + 50 WHERE id = $1`, resEnglishA)

	if err := store.Retire(t.Context(), resEnglishA); err != nil {
		t.Fatalf("retire: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM galgame_resource WHERE id = $1`, resEnglishA); n != 0 {
		t.Error("the resource row is still there")
	}
	if n := count(t, db, `SELECT COUNT(*) FROM galgame_resource_link WHERE galgame_resource_id = $1`, resEnglishA) +
		count(t, db, `SELECT COUNT(*) FROM galgame_resource_like WHERE galgame_resource_id = $1`, resEnglishA); n != 0 {
		t.Errorf("%d link and like rows outlived the resource", n)
	}
	if n := count(t, db, `SELECT resource_count FROM galgame WHERE id = $1`, workEnglish); n != 1 {
		t.Errorf("resource_count = %d, want 1", n)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM galgame_resource_relocation
		WHERE resource_id = $1 AND retired_at IS NOT NULL AND destination_id = 501 AND destination_public
		  AND jsonb_array_length(payload->'links') = 2`, resEnglishA); n != 1 {
		t.Error("the ledger row lost its receipt or its snapshot")
	}
	if n := count(t, db, `SELECT COUNT(*) FROM galgame_resource WHERE id = $1`, resEnglishB); n != 1 {
		t.Error("a resource with no receipt was deleted")
	}
}

func TestRetireRefusesAResourceEditedAfterItsSnapshot(t *testing.T) {
	db, store := seed(t)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishA, 501, true); err != nil {
		t.Fatal(err)
	}
	res, err := db.Exec(t.Context(), `UPDATE galgame_resource_link SET url = 'https://pan.example/replaced'
		WHERE galgame_resource_id = $1 AND url = 'https://pan.example/second'`, resEnglishA)
	if err != nil || res.RowsAffected() != 1 {
		t.Fatalf("edit the links: %d rows, %v", res.RowsAffected(), err)
	}

	if err := store.Retire(t.Context(), resEnglishA); !errors.Is(err, ErrChanged) {
		t.Fatalf("retire = %v, want a refusal: LetMoe holds the old link", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM galgame_resource WHERE id = $1`, resEnglishA); n != 1 {
		t.Error("the edited resource was deleted")
	}
}

func TestCensusCountsCandidatesAndTheLedgerTogether(t *testing.T) {
	_, store := seed(t)
	before, err := store.Census(t.Context(), Selection{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishA, 501, true); err != nil {
		t.Fatal(err)
	}
	after, err := store.Census(t.Context(), Selection{})
	if err != nil {
		t.Fatal(err)
	}
	if before.Works < 2 || before.Resources < 3 || after.Resources != before.Resources {
		t.Errorf("candidates: before %+v, after %+v, want the seeded en and ko works in both", before, after)
	}
	if after.Snapshots-before.Snapshots != 3 || after.Pushed-before.Pushed != 1 {
		t.Errorf("ledger: before %+v, after %+v, want 3 new snapshots and 1 pushed", before, after)
	}
}

func TestDropLikesTakesDeletedAccountsOutOfUnpushedSnapshotsOnly(t *testing.T) {
	db, store := seed(t)
	const stays = 940_340_004
	testdb.Exec(t, db, `INSERT INTO galgame_resource_like (galgame_resource_id, user_id, updated) VALUES
		($1, $2, now()), ($3, $4, now())`, resEnglishA, stays, resEnglishB, liker)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishB, 7002, true); err != nil {
		t.Fatal(err)
	}

	likers, err := store.UnpushedLikers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	mine := map[int]bool{}
	for _, id := range likers {
		mine[id] = id == liker || id == stays
	}
	if !mine[liker] || !mine[stays] {
		t.Fatalf("unpushed likers = %v, want both likers of the unpushed resource", likers)
	}

	if n, err := store.DropLikes(t.Context(), nil); err != nil || n != 0 {
		t.Fatalf("DropLikes(nil) = %d, %v", n, err)
	}
	if _, err := store.DropLikes(t.Context(), []int{liker}); err != nil {
		t.Fatal(err)
	}
	likes := func(res int) string {
		var out string
		testdb.Read(t, db, &out, `SELECT COALESCE(string_agg(k->>'user_id', ',' ORDER BY ord), '')
			FROM galgame_resource_relocation m, jsonb_array_elements(m.payload->'likes') WITH ORDINALITY AS t(k, ord)
			WHERE m.resource_id = $1`, res)
		return out
	}
	if got := likes(resEnglishA); got != "940340004" {
		t.Errorf("unpushed snapshot likes = %q, want only the account that still exists", got)
	}
	if got := likes(resEnglishB); got != "940340002" {
		t.Errorf("pushed snapshot likes = %q, want it left as LetMoe was sent it", got)
	}
	if err := store.Retire(t.Context(), resEnglishB); err != nil {
		t.Fatalf("retire after a like was dropped elsewhere: %v", err)
	}
}

func TestUnsyncedWorksAreTheOnesHoldingResourcesWithNoLanguageYet(t *testing.T) {
	db, store := seed(t)
	testdb.Exec(t, db, `UPDATE galgame SET original_language = NULL WHERE id = $1`, workKorean)
	testdb.Exec(t, db, `DELETE FROM galgame_resource WHERE id = $1`, resKorean)
	ids, err := store.UnsyncedWorks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var mine []int
	for _, id := range ids {
		if id >= workEnglish && id <= workKorean {
			mine = append(mine, id)
		}
	}
	if len(mine) != 1 || mine[0] != workUnsynced {
		t.Errorf("unsynced works = %v, want only the one that holds a resource and has no language", mine)
	}
}

func TestReceiptsListsWhatLetMoeAnsweredInItsOwnShape(t *testing.T) {
	_, store := seed(t)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishA, 7001, true); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishB, 7002, false); err != nil {
		t.Fatal(err)
	}
	all, err := store.Receipts(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := map[int]Receipt{}
	for _, r := range all {
		if r.ForumID >= resEnglishA && r.ForumID <= resKorean {
			got[r.ForumID] = r
		}
	}
	if len(got) != 2 || got[resEnglishA].ResourceID != 7001 || !got[resEnglishA].Public ||
		got[resEnglishB].ResourceID != 7002 || got[resEnglishB].Public {
		t.Errorf("receipts = %+v, want the two pushed resources and not the Korean one still waiting", got)
	}
}

func TestSnapshotSendsTheEditTimeWhenAResourceWasEditedAfterItWasWritten(t *testing.T) {
	db, store := seed(t)
	testdb.Exec(t, db, `UPDATE galgame_resource SET update_time = '2026-07-01 00:00:00+00', edited = '2026-09-01 00:00:00+00' WHERE id = $1`, resEnglishA)
	testdb.Exec(t, db, `UPDATE galgame_resource SET update_time = '2026-07-01 00:00:00+00', edited = NULL WHERE id = $1`, resEnglishB)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	sent := func(res int) string {
		var out string
		testdb.Read(t, db, &out, `SELECT to_char((payload->>'update_time')::timestamptz AT TIME ZONE 'UTC', 'YYYY-MM-DD')
			FROM galgame_resource_relocation WHERE resource_id = $1`, res)
		return out
	}
	if got := sent(resEnglishA); got != "2026-09-01" {
		t.Errorf("edited resource: update_time sent = %q, want the edit time", got)
	}
	if got := sent(resEnglishB); got != "2026-07-01" {
		t.Errorf("never edited resource: update_time sent = %q, want the column as it is", got)
	}
}

func TestRetireTakesTheFeedRowsOfTheResourcesCommentsAlong(t *testing.T) {
	db, store := seed(t)
	const commentA, commentB = 2_000_340_201, 2_000_340_202
	clean := func() {
		testdb.Exec(t, db, "DELETE FROM feed_activity WHERE type = 'GALGAME_RESOURCE_COMMENT_CREATION' AND source_id = ANY($1)", []int{commentA, commentB})
	}
	clean()
	t.Cleanup(clean)
	for id, res := range map[int]int{commentA: resEnglishA, commentB: resEnglishB} {
		testdb.Exec(t, db, `INSERT INTO feed_activity (type, source_id, user_id, work_id, content, link, is_nsfw, created)
			VALUES ('GALGAME_RESOURCE_COMMENT_CREATION', $1, $2, 0, 'a comment', $3, false, now())`,
			id, liker, "/galgame/resource/"+strconv.Itoa(res))
	}
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishA, 7001, true); err != nil {
		t.Fatal(err)
	}
	if err := store.Retire(t.Context(), resEnglishA); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM feed_activity WHERE type = 'GALGAME_RESOURCE_COMMENT_CREATION' AND source_id = $1`, commentA); n != 0 {
		t.Errorf("comment feed rows of the retired resource = %d, want 0: their link is a page that is gone", n)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM feed_activity WHERE type = 'GALGAME_RESOURCE_COMMENT_CREATION' AND source_id = $1`, commentB); n != 1 {
		t.Errorf("comment feed rows of a resource still here = %d, want 1", n)
	}
}

func TestForgetEmptiesRetiredSnapshotsAndKeepsTheRedirect(t *testing.T) {
	db, store := seed(t)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishA, 7001, true); err != nil {
		t.Fatal(err)
	}
	if err := store.Retire(t.Context(), resEnglishA); err != nil {
		t.Fatal(err)
	}
	mine := `resource_id BETWEEN 2000340101 AND 2000340106`
	if n, err := store.Forget(t.Context(), true); err != nil || n < 1 {
		t.Fatalf("dry run = %d, %v; want at least the retired one", n, err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM galgame_resource_relocation WHERE payload = '{}'::jsonb AND `+mine); n != 0 {
		t.Fatalf("a dry run emptied %d snapshots", n)
	}
	if _, err := store.Forget(t.Context(), false); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM galgame_resource_relocation WHERE payload = '{}'::jsonb AND `+mine); n != 1 {
		t.Errorf("emptied snapshots = %d, want only the retired one: the rest are still the only copy", n)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM galgame_resource_relocation
		WHERE resource_id = $1 AND destination_id = 7001 AND retired_at IS NOT NULL`, resEnglishA); n != 1 {
		t.Errorf("the retired row lost its receipt")
	}
	if _, err := store.Recipients(t.Context()); err != nil {
		t.Errorf("recipients after forget: %v", err)
	}
}
