package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"kun-galgame-api/internal/infrastructure/database"
	purgeRepo "kun-galgame-api/internal/platform/purge/repository"
	"kun-galgame-api/pkg/communityclient"
	"kun-galgame-api/pkg/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const stagingDBName = "kungalgame_purge_staging"

type colCheck struct {
	table, col string
	mode       string
	why        string
}

// Derived from the purge's own coverage list, so a column added there is
// checked here without a second edit.
func colChecks() []colCheck {
	out := make([]colCheck, 0, len(purgeRepo.UserColumns))
	for _, c := range purgeRepo.UserColumns {
		mode := "keep"
		if c.Handling == purgeRepo.HandlingDelete || c.Handling == purgeRepo.HandlingTransfer {
			mode = "zero"
		}
		out = append(out, colCheck{table: c.Table, col: c.Column, mode: mode, why: c.Why})
	}
	return out
}

type counterCheck struct {
	parent, countCol, child, fk string
	agg                         string
}

var counterChecks = []counterCheck{
	{"topic", "reply_count", "topic_reply", "topic_id", ""},
	{"topic", "comment_count", "topic_comment", "topic_id", ""},
	{"topic", "like_count", "topic_reaction", "topic_id", "COUNT(*) FILTER (WHERE reaction = 'like')"},
	{"topic", "dislike_count", "topic_reaction", "topic_id", "COUNT(*) FILTER (WHERE reaction = 'dislike')"},
	{"topic", "favorite_count", "topic_favorite", "topic_id", ""},
	{"topic", "upvote_count", "topic_upvote", "topic_id", ""},
	{"topic_reply", "like_count", "topic_reply_reaction", "topic_reply_id", "COUNT(*) FILTER (WHERE reaction = 'like')"},
	{"topic_reply", "dislike_count", "topic_reply_reaction", "topic_reply_id", "COUNT(*) FILTER (WHERE reaction = 'dislike')"},
	{"topic_poll_option", "vote_count", "topic_poll_vote", "option_id", ""},
	{"galgame", "rating_count", "galgame_rating", "work_id", ""},
	{"galgame", "resource_count", "galgame_resource", "work_id", ""},
	{"galgame", "like_count", "galgame_like", "work_id", ""},
	{"topic_lottery", "entry_count", "topic_lottery_entry", "lottery_id", ""},
	{"galgame_quiz", "favorite_count", "galgame_quiz_favorite", "quiz_id", ""},
	{"galgame_quiz", "answer_count", "galgame_quiz_answer", "quiz_id", "COUNT(*) FILTER (WHERE role = 'answerer')"},
	{"galgame_quiz", "correct_count", "galgame_quiz_answer", "quiz_id", "COUNT(*) FILTER (WHERE is_correct)"},
	{"galgame_quiz", "quality_sum", "galgame_quiz_answer", "quiz_id", "COALESCE(SUM(quality_rating), 0)"},
	{"galgame_quiz", "quality_count", "galgame_quiz_answer", "quiz_id", "COUNT(*) FILTER (WHERE quality_rating > 0)"},
	{"galgame_rating", "like_count", "galgame_rating_like", "galgame_rating_id", ""},
	{"galgame_resource", "like_count", "galgame_resource_like", "galgame_resource_id", ""},
	{"galgame_website", "like_count", "galgame_website_like", "website_id", ""},
	{"galgame_website", "favorite_count", "galgame_website_favorite", "website_id", ""},
	{"galgame_toolset", "favorite_count", "galgame_toolset_favorite", "toolset_id", ""},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: purge-staging-verify <userID>")
		os.Exit(2)
	}
	userID, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("invalid userID:", err)
		os.Exit(2)
	}
	dsn := os.Getenv("KUN_STAGING_URL")
	if dsn == "" {
		fmt.Println("KUN_STAGING_URL not set")
		os.Exit(2)
	}

	ctx := context.Background()
	pool, err := database.Open(ctx, config.DatabaseConfig{URL: dsn, MaxOpenConns: 4})
	if err != nil {
		fmt.Println("connect:", err)
		os.Exit(1)
	}
	one := func(conn database.Conn, sql string, args ...any) int64 {
		n, err := database.Value[int64](ctx, conn, sql, args...)
		if err != nil {
			fmt.Printf("%s: %v\n", sql, err)
			os.Exit(1)
		}
		return n
	}

	dbName, err := database.Value[string](ctx, pool, "SELECT current_database()")
	if err != nil {
		fmt.Println("connect:", err)
		os.Exit(1)
	}
	if dbName != stagingDBName {
		fmt.Printf("REFUSING: connected to %q, not %q\n", dbName, stagingDBName)
		os.Exit(1)
	}
	fmt.Printf("== purge-staging-verify on %q, user %d ==\n\n", dbName, userID)

	count := func(table, col string) int64 {
		return one(pool, "SELECT COUNT(*) FROM "+table+" WHERE "+col+" = $1", userID)
	}
	counterDrift := func(c counterCheck) int64 {
		agg := c.agg
		if agg == "" {
			agg = "COUNT(*)"
		}
		return one(pool, fmt.Sprintf(
			"SELECT COUNT(*) FROM %s p WHERE p.%s <> (SELECT %s FROM %s c WHERE c.%s = p.id)",
			c.parent, c.countCol, agg, c.child, c.fk))
	}

	pass := true
	fail := func(format string, a ...any) {
		pass = false
		fmt.Printf("  FAIL: "+format+"\n", a...)
	}

	fmt.Println("[1] pre-purge footprint (non-zero columns):")
	var preTotal int64
	preFootprint := map[string]int64{}
	for _, c := range colChecks() {
		if n := count(c.table, c.col); n > 0 {
			preFootprint[c.table+"."+c.col] = n
			preTotal += n
			fmt.Printf("    %-28s %-15s %d\n", c.table, c.col, n)
		}
	}
	preDrift := map[string]int64{}
	for _, c := range counterChecks {
		preDrift[c.parent+"."+c.countCol] = counterDrift(c)
	}
	staleLastMsg := func() int64 {
		return one(pool, "SELECT COUNT(*) FROM chat_room cr WHERE cr.last_message_sender_id IS NOT NULL "+
			"AND NOT EXISTS (SELECT 1 FROM chat_message m WHERE m.chat_room_id=cr.id AND m.sender_id=cr.last_message_sender_id)")
	}
	preStale := staleLastMsg()

	fmt.Println("\n[2] running PurgeRepository.PurgeUserContent ...")
	repo := purgeRepo.NewPurgeRepository(pool)
	preview, cerr := repo.CountUserContent(ctx, userID)
	if cerr != nil {
		fail("preview count errored: %v", cerr)
	}
	receipt, perr := repo.PurgeUserContent(ctx, userID, 0)
	if perr != nil {
		fail("purge returned error: %v", perr)
		fmt.Println("\nRESULT: FAIL")
		os.Exit(1)
	}
	fmt.Printf("    preview Total=%d; purge %s archived %d rows across %d tables\n",
		preview.Total, receipt.PurgeID, sumArchived(receipt), len(receipt.Archived))

	fmt.Println("\n[3] completeness — every traced column must be 0 (except by-design keeps):")
	for _, c := range colChecks() {
		n := count(c.table, c.col)
		switch c.mode {
		case "zero":
			if n != 0 {
				fail("%s.%s still has %d rows for user %d", c.table, c.col, n, userID)
			}
		case "keep":
			if n > 0 {
				fmt.Printf("    keep  %-26s %-15s %d  (%s)\n", c.table, c.col, n, c.why)
			}
		}
	}
	if pass {
		fmt.Println("    OK — all must-zero columns are 0")
	}

	fmt.Println("\n[4] counter integrity — drift must not increase vs pre-purge:")
	for _, c := range counterChecks {
		key := c.parent + "." + c.countCol
		post := counterDrift(c)
		if post > preDrift[key] {
			fail("%s drift increased %d -> %d", key, preDrift[key], post)
		} else if post != preDrift[key] {
			fmt.Printf("    %-32s drift %d -> %d (improved)\n", key, preDrift[key], post)
		}
	}
	if pass {
		fmt.Println("    OK — no counter left worse than before")
	}

	fmt.Println("\n[5] orphan checks:")
	orphan := func(label, sql string) {
		if n := one(pool, sql); n != 0 {
			fail("%s: %d orphan rows", label, n)
		}
	}
	orphan("topic_reply without topic", "SELECT COUNT(*) FROM topic_reply r WHERE NOT EXISTS (SELECT 1 FROM topic t WHERE t.id=r.topic_id)")
	orphan("topic_comment without reply", "SELECT COUNT(*) FROM topic_comment c WHERE NOT EXISTS (SELECT 1 FROM topic_reply r WHERE r.id=c.topic_reply_id)")
	orphan("chat_message in deleted room", "SELECT COUNT(*) FROM chat_message m WHERE NOT EXISTS (SELECT 1 FROM chat_room cr WHERE cr.id=m.chat_room_id)")
	orphan("chat_room_participant in deleted room", "SELECT COUNT(*) FROM chat_room_participant p WHERE NOT EXISTS (SELECT 1 FROM chat_room cr WHERE cr.id=p.chat_room_id)")
	orphan("topic_reaction without topic", "SELECT COUNT(*) FROM topic_reaction r WHERE NOT EXISTS (SELECT 1 FROM topic t WHERE t.id=r.topic_id)")
	orphan("topic_reply_reaction without reply", "SELECT COUNT(*) FROM topic_reply_reaction r WHERE NOT EXISTS (SELECT 1 FROM topic_reply x WHERE x.id=r.topic_reply_id)")
	orphan("topic_lottery without topic", "SELECT COUNT(*) FROM topic_lottery l WHERE NOT EXISTS (SELECT 1 FROM topic t WHERE t.id=l.topic_id)")
	orphan("private chat_room missing a side", "SELECT COUNT(*) FROM chat_room cr WHERE cr.type='private' AND (SELECT COUNT(*) FROM chat_room_participant p WHERE p.chat_room_id=cr.id) < 2")
	if pass {
		fmt.Println("    OK — no orphans")
	}
	if postStale := staleLastMsg(); postStale > preStale {
		fail("chat_room stale last_message_sender increased %d -> %d", preStale, postStale)
	} else {
		fmt.Printf("    last_message_sender staleness %d -> %d (pre-existing drift, not increased)\n", preStale, postStale)
	}

	fmt.Println("\n[6] idempotency — re-run purge:")
	receipt2, perr2 := repo.PurgeUserContent(ctx, userID, 0)
	if perr2 != nil {
		fail("second purge errored: %v", perr2)
	} else if n := sumArchived(receipt2); n != 0 {
		fail("second purge still changed %d rows (expected 0): %v", n, receipt2.Archived)
	} else {
		fmt.Println("    OK — second run changed nothing and errored not")
	}

	fmt.Println("\n[8] restore — user_purge_restore inside a transaction that is rolled back:")
	verifyRestore(ctx, pool, one, fail, receipt, userID, preFootprint)

	fmt.Println("\n[7] community purge — author has 0 visible posts:")
	verifyCommunityPurge(fail, userID)

	fmt.Printf("\nRESULT: %s\n", map[bool]string{true: "PASS", false: "FAIL"}[pass])
	if !pass {
		os.Exit(1)
	}
}

func sumArchived(r purgeRepo.PurgeReceipt) int64 {
	var n int64
	for _, v := range r.Archived {
		n += v
	}
	return n
}

func verifyRestore(ctx context.Context, pool *pgxpool.Pool, one func(database.Conn, string, ...any) int64, fail func(string, ...any), receipt purgeRepo.PurgeReceipt, userID int, pre map[string]int64) {
	errRollback := errors.New("rollback")
	err := database.InTx(ctx, pool, func(tx pgx.Tx) error {
		report, err := database.Rows[purgeRepo.RestoreRow](ctx, tx, "SELECT * FROM user_purge_restore($1)", receipt.PurgeID)
		if err != nil {
			return err
		}
		for _, r := range report {
			if r.Archived != r.Restored {
				fmt.Printf("    skipped %-26s %-6s %d of %d\n", r.TableName, r.Operation, r.Archived-r.Restored, r.Archived)
			}
		}
		for _, c := range colChecks() {
			if c.mode != "zero" {
				continue
			}
			got := one(tx, "SELECT COUNT(*) FROM "+c.table+" WHERE "+c.col+" = $1", userID)
			if want := pre[c.table+"."+c.col]; got != want {
				fail("after restore %s.%s has %d rows, want %d", c.table, c.col, got, want)
			}
		}
		return errRollback
	})
	if err != nil && !errors.Is(err, errRollback) {
		fail("restore errored: %v", err)
		return
	}
	fmt.Println("    done — rolled back, the staging copy stays purged")
}

func verifyCommunityPurge(fail func(string, ...any), userID int) {
	base := os.Getenv("KUN_COMMUNITY_API_BASE")
	clientID := os.Getenv("OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("OAUTH_CLIENT_SECRET")
	if base == "" || clientID == "" || clientSecret == "" {
		fmt.Println("    SKIP — community S2S not configured (set KUN_COMMUNITY_API_BASE + client creds)")
		return
	}

	cli := communityclient.New(communityclient.Config{BaseURL: base, ClientID: clientID, ClientSecret: clientSecret})
	ctx := context.Background()
	if _, err := cli.AuthorPurge(ctx, int64(userID)); err != nil {
		fail("community AuthorPurge errored: %v", err)
		return
	}
	stats, err := cli.AuthorStats(ctx, []int64{int64(userID)})
	if err != nil {
		fail("community AuthorStats errored: %v", err)
		return
	}
	var visible int64
	for _, st := range stats.Stats {
		if st.AuthorID == int64(userID) {
			visible = st.VisiblePosts
		}
	}
	if visible != 0 {
		fail("community author %d still has %d visible posts after purge", userID, visible)
		return
	}
	fmt.Println("    OK — author has 0 visible community posts")
}
