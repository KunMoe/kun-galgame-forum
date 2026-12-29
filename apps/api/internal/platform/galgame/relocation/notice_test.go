package relocation

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"kun-galgame-api/internal/infrastructure/database/testdb"
)

const announcer = 940_340_003

func TestNoticeFitsTheNotificationColumnWhateverTheWorkIsCalled(t *testing.T) {
	name := strings.Repeat("とても長い作品名", 40)
	for _, m := range []Recipient{
		{ResourceID: resEnglishA, WorkID: workEnglish, DestinationID: 9_000_000_000_001, DestinationPublic: true},
		{ResourceID: resEnglishA, WorkID: workEnglish, DestinationID: 9_000_000_000_001, DestinationPublic: true, Liked: true},
		{ResourceID: resEnglishA, WorkID: workEnglish, DestinationID: 9_000_000_000_001},
		{ResourceID: resEnglishA, WorkID: workEnglish, DestinationID: 9_000_000_000_001, Liked: true},
	} {
		got := Notice(name, m)
		if n := utf8.RuneCountInString(got); n > 233 {
			t.Errorf("public=%v liked=%v: %d runes, message.content holds 233", m.DestinationPublic, m.Liked, n)
		}
		if !strings.Contains(got, m.URL()+" ") {
			t.Errorf("public=%v liked=%v: %q does not carry %s followed by a space", m.DestinationPublic, m.Liked, got, m.URL())
		}
	}
}

func TestNoticeSendsOnlyTheUploaderToAResourceLetMoeHoldsBack(t *testing.T) {
	for _, c := range []struct {
		m    Recipient
		want string
	}{
		{Recipient{WorkID: 148, DestinationID: 7001, DestinationPublic: true}, "https://www.letmoe.com/resource/7001"},
		{Recipient{WorkID: 148, DestinationID: 7001, DestinationPublic: true, Liked: true}, "https://www.letmoe.com/resource/7001"},
		{Recipient{WorkID: 148, DestinationID: 7002}, "https://www.letmoe.com/resource/7002"},
		{Recipient{WorkID: 148, DestinationID: 7002, Liked: true}, "https://www.letmoe.com/game/148"},
	} {
		if got := c.m.URL(); got != c.want {
			t.Errorf("public=%v liked=%v: URL = %q, want %q", c.m.DestinationPublic, c.m.Liked, got, c.want)
		}
	}
}

func TestNotifyTellsTheUploaderAndTheLikersOfRetiredResourcesOnce(t *testing.T) {
	db, store := seed(t)
	clean := func() {
		testdb.Exec(t, db, "DELETE FROM message WHERE receiver_id = ANY($1)", []int{uploader, liker, announcer})
	}
	clean()
	t.Cleanup(clean)
	testdb.Exec(t, db, `INSERT INTO galgame_resource_like (galgame_resource_id, user_id, updated) VALUES ($1, $2, now())`,
		resEnglishA, uploader)

	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	for id, dest := range map[int]int64{resEnglishA: 7001, resEnglishB: 7002} {
		if err := store.SaveReceipt(t.Context(), id, dest, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Retire(t.Context(), resEnglishA); err != nil {
		t.Fatal(err)
	}

	recipients, err := store.Recipients(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var mine []Recipient
	for _, r := range recipients {
		if r.ResourceID >= resEnglishA && r.ResourceID <= resKorean {
			mine = append(mine, r)
		}
	}
	if len(mine) != 2 || mine[0].ReceiverID != uploader || mine[0].Liked || mine[1].ReceiverID != liker || !mine[1].Liked {
		t.Fatalf("recipients = %+v, want the uploader then the liker of the retired resource; a resource still on the forum and the uploader's own like tell nobody", mine)
	}

	for round := 1; round <= 2; round++ {
		for _, r := range mine {
			created, err := store.Notify(t.Context(), announcer, r, Notice("Doki Doki", r))
			if err != nil {
				t.Fatal(err)
			}
			if created != (round == 1) {
				t.Errorf("round %d, receiver %d: created = %v", round, r.ReceiverID, created)
			}
		}
	}
	var rows []struct {
		ReceiverID int
		SenderID   int
		Type       string
		Link       string
		Content    string
		Status     string
	}
	testdb.Read(t, db, &rows, `SELECT receiver_id, sender_id, type, link, content, status FROM message
		WHERE receiver_id = ANY($1) ORDER BY receiver_id`, []int{uploader, liker})
	if len(rows) != 2 {
		t.Fatalf("message rows = %d, want one per reader", len(rows))
	}
	for _, row := range rows {
		if row.SenderID != announcer || row.Type != "resource-relocated" || row.Status != "unread" ||
			row.Link != "/galgame/resource/2000340101" || !strings.Contains(row.Content, "https://www.letmoe.com/resource/7001") {
			t.Errorf("row = %+v", row)
		}
	}
	if !strings.Contains(rows[0].Content, "您发布的《Doki Doki》") || !strings.Contains(rows[1].Content, "您点赞过的《Doki Doki》") {
		t.Errorf("contents = %q / %q", rows[0].Content, rows[1].Content)
	}
	var refs []string
	testdb.Read(t, db, &refs, `SELECT subject_kind || ':' || subject_id || ' ' || root_kind || ':' || root_id FROM message
		WHERE receiver_id = ANY($1) ORDER BY receiver_id`, []int{uploader, liker})
	want := fmt.Sprintf("resource:%d work:%d", resEnglishA, workEnglish)
	if len(refs) != 2 || refs[0] != want || refs[1] != want {
		t.Errorf("refs = %q, want %q for both readers", refs, want)
	}

	self := mine[0]
	self.ReceiverID = announcer
	if created, err := store.Notify(t.Context(), announcer, self, "x"); err != nil || created {
		t.Errorf("the sender notified itself: created=%v err=%v", created, err)
	}
}

func TestSummaryNoticeFitsTheNotificationColumn(t *testing.T) {
	for _, m := range []Summary{
		{Uploaded: 99_999, Works: 9_999, HeldBack: 99_999, Liked: 99_999},
		{Uploaded: 3, Works: 2},
		{Liked: 4},
	} {
		got := SummaryNotice(m)
		if n := utf8.RuneCountInString(got); n > 233 {
			t.Errorf("%+v: %d runes, message.content holds 233", m, n)
		}
		if m.Uploaded == 0 && strings.Contains(got, "也") {
			t.Errorf("%+v: a liker who uploaded nothing reads %q", m, got)
		}
		if !strings.HasSuffix(got, noticeReason) {
			t.Errorf("%+v: %q does not end with the reason", m, got)
		}
	}
}

func TestSummariesCoverOneBatchAndNotifyOnce(t *testing.T) {
	db, store := seed(t)
	const topicID = 2_000_340_900
	clean := func() {
		testdb.Exec(t, db, "DELETE FROM message WHERE receiver_id = ANY($1)", []int{uploader, liker, announcer})
	}
	clean()
	t.Cleanup(clean)
	if _, err := store.Snapshot(t.Context(), Selection{}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishA, 7001, true); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReceipt(t.Context(), resEnglishB, 7002, false); err != nil {
		t.Fatal(err)
	}
	before := time.Now().Add(-time.Minute)
	for _, id := range []int{resEnglishA, resEnglishB} {
		if err := store.Retire(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}

	mine := func(since time.Time) map[int]Summary {
		t.Helper()
		all, err := store.Summaries(t.Context(), since)
		if err != nil {
			t.Fatal(err)
		}
		out := map[int]Summary{}
		for _, s := range all {
			if s.ReceiverID == uploader || s.ReceiverID == liker {
				out[s.ReceiverID] = s
			}
		}
		return out
	}
	if got := mine(time.Now().Add(time.Hour)); len(got) != 0 {
		t.Errorf("summaries after the batch = %+v, want none", got)
	}
	got := mine(before)
	if u := got[uploader]; u.Uploaded != 2 || u.Works != 1 || u.HeldBack != 1 || u.Liked != 0 {
		t.Errorf("uploader summary = %+v, want 2 resources of 1 work, 1 held back", u)
	}
	if l := got[liker]; l.Uploaded != 0 || l.Liked != 1 {
		t.Errorf("liker summary = %+v, want 1 liked resource", l)
	}

	for round := 1; round <= 2; round++ {
		for _, s := range got {
			created, err := store.NotifySummary(t.Context(), announcer, topicID, s)
			if err != nil {
				t.Fatal(err)
			}
			if created != (round == 1) {
				t.Errorf("round %d, receiver %d: created = %v", round, s.ReceiverID, created)
			}
		}
	}
	var refs []string
	testdb.Read(t, db, &refs, `SELECT link || ' ' || subject_kind || ':' || subject_id FROM message
		WHERE receiver_id = ANY($1) ORDER BY receiver_id`, []int{uploader, liker})
	want := fmt.Sprintf("/topic/%d topic:%d", topicID, topicID)
	if len(refs) != 2 || refs[0] != want || refs[1] != want {
		t.Errorf("link and ref = %q, want %q for both readers", refs, want)
	}
}

func TestAnnouncePostsOneTopicInTheForumSection(t *testing.T) {
	db, store := seed(t)
	clean := func() {
		testdb.Exec(t, db, "DELETE FROM topic WHERE user_id = $1", announcer)
	}
	clean()
	t.Cleanup(clean)
	if _, err := store.Announce(t.Context(), announcer, "  ", "body"); err == nil {
		t.Error("an announcement without a title was posted")
	}
	id, err := store.Announce(t.Context(), announcer, " 资源搬迁公告 ", "正文\n\n第二段")
	if err != nil {
		t.Fatal(err)
	}
	var topic struct {
		Title       string
		Content     string
		Category    string
		AccessScope string
		Status      int
	}
	testdb.Read(t, db, &topic, `SELECT title, content, category, access_scope, status FROM topic WHERE id = $1`, id)
	if topic.Title != "资源搬迁公告" || topic.Content != "正文\n\n第二段" || topic.Category != "others" || topic.AccessScope != "public" || topic.Status != 0 {
		t.Errorf("topic = %+v", topic)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM topic_section_relation r JOIN topic_section s ON s.id = r.topic_section_id
		WHERE r.topic_id = $1 AND s.name = 'site'`, id); n != 1 {
		t.Errorf("site relations = %d, want 1", n)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM topic_subscription WHERE topic_id = $1 AND user_id = $2 AND notification_level = 'watching'`,
		id, announcer); n != 1 {
		t.Errorf("author watch rows = %d, want 1", n)
	}

	if _, err := store.Announce(t.Context(), announcer, "资源搬迁公告", "again"); !errors.Is(err, ErrAnnounced) {
		t.Errorf("second announce: err = %v, want ErrAnnounced", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM topic WHERE user_id = $1`, announcer); n != 1 {
		t.Errorf("topics by the announcer = %d, want 1", n)
	}
}
