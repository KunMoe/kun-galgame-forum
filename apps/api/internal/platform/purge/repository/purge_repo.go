package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"kun-galgame-api/internal/infrastructure/database"
	lotteryModel "kun-galgame-api/internal/platform/topic/lottery/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A purge deletes from forty tables whose names come out of lists, so its
// statements are composed here instead of being generated from a query file.
type PurgeRepository struct {
	pool *pgxpool.Pool
}

func NewPurgeRepository(pool *pgxpool.Pool) *PurgeRepository {
	return &PurgeRepository{pool: pool}
}

var ErrLotteryDrawing = errors.New("purge: one of the user's lotteries is being drawn")

type UserContentCounts struct {
	Topics           int64
	Replies          int64
	TopicComments    int64
	Ratings          int64
	Resources        int64
	Websites         int64
	Toolsets         int64
	ToolsetResources int64
	Polls            int64
	Lotteries        int64
	Drafts           int64
	Quizzes          int64
	Collections      int64
	Todos            int64
	ChatMessages     int64
	Messages         int64
	Interactions     int64
	Total            int64
}

type PurgeReceipt struct {
	PurgeID  uuid.UUID
	Archived map[string]int64
}

func (r *PurgeRepository) CountUserContent(ctx context.Context, userID int) (UserContentCounts, error) {
	var s UserContentCounts
	count := func(into *int64, table, column string) error {
		n, err := database.Value[int64](ctx, r.pool, `SELECT COUNT(*) FROM `+table+` WHERE `+column+` = $1`, userID)
		if err != nil {
			return fmt.Errorf("count %s.%s: %w", table, column, err)
		}
		*into += n
		s.Total += n
		return nil
	}
	counts := []struct {
		into          *int64
		table, column string
	}{
		{&s.Topics, "topic", "user_id"},
		{&s.Replies, "topic_reply", "user_id"},
		{&s.TopicComments, "topic_comment", "user_id"},
		{&s.Ratings, "galgame_rating", "user_id"},
		{&s.Resources, "galgame_resource", "user_id"},
		{&s.Websites, "galgame_website", "user_id"},
		{&s.Toolsets, "galgame_toolset", "user_id"},
		{&s.ToolsetResources, "galgame_toolset_resource", "user_id"},
		{&s.Polls, "topic_poll", "user_id"},
		{&s.Lotteries, "topic_lottery", "user_id"},
		{&s.Drafts, "topic_draft", "user_id"},
		{&s.Quizzes, "galgame_quiz", "user_id"},
		{&s.Collections, "galgame_collection", "user_id"},
		{&s.Todos, "todo", "user_id"},
		{&s.ChatMessages, "chat_message", "sender_id"},
		{&s.Messages, "message", "sender_id"},
		{&s.Messages, "message", "receiver_id"},
	}
	for _, c := range counts {
		if err := count(c.into, c.table, c.column); err != nil {
			return s, err
		}
	}
	for _, it := range interactionDeletes {
		if err := count(&s.Interactions, it.table, "user_id"); err != nil {
			return s, err
		}
	}
	return s, nil
}

// PurgeUserContent runs with the kungal.purge_* settings, so migration 120's
// trigger archives every row the transaction deletes, inserts or changes,
// cascades included.
func (r *PurgeRepository) PurgeUserContent(ctx context.Context, userID, operatorID int) (PurgeReceipt, error) {
	receipt := PurgeReceipt{PurgeID: uuid.New(), Archived: map[string]int64{}}
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		p := purge{tx: tx, userID: userID}
		if err := p.arm(ctx, receipt.PurgeID, operatorID); err != nil {
			return err
		}
		if err := p.refuseDrawingLottery(ctx); err != nil {
			return err
		}
		if err := p.run(ctx); err != nil {
			return err
		}
		archived, err := database.Rows[struct {
			TableName string
			Rows      int64
		}](ctx, tx, `SELECT table_name, count(*) AS rows FROM user_purge_archive WHERE purge_id = $1 GROUP BY table_name`, receipt.PurgeID)
		for _, a := range archived {
			receipt.Archived[a.TableName] = a.Rows
		}
		return err
	})
	if err != nil {
		return PurgeReceipt{}, err
	}
	return receipt, nil
}

type purge struct {
	tx     pgx.Tx
	userID int
}

func (p purge) arm(ctx context.Context, purgeID uuid.UUID, operatorID int) error {
	_, err := p.tx.Exec(ctx, `SELECT set_config('kungal.purge_id', $1, true),
			set_config('kungal.purge_target_user_id', $2, true),
			set_config('kungal.purge_operator_id', $3, true)`,
		purgeID.String(), strconv.Itoa(p.userID), strconv.Itoa(operatorID))
	return err
}

func (p purge) refuseDrawingLottery(ctx context.Context) error {
	states, err := database.Column[string](ctx, p.tx, `SELECT status FROM topic_lottery
		WHERE user_id = $1 OR topic_id IN (SELECT id FROM topic WHERE user_id = $1) FOR UPDATE`, p.userID)
	if err != nil {
		return err
	}
	if slices.Contains(states, lotteryModel.LotteryStatusDrawing) {
		return ErrLotteryDrawing
	}
	return nil
}

// ids reads the parents whose cached state the deletes are about to make wrong.
func (p purge) ids(ctx context.Context, sql string) ([]int, error) {
	return database.Column[int](ctx, p.tx, sql, p.userID)
}

func (p purge) exec(ctx context.Context, sql string, args ...any) error {
	_, err := p.tx.Exec(ctx, sql, args...)
	return err
}

func (p purge) run(ctx context.Context) error {
	topics, err := p.ids(ctx, `SELECT topic_id FROM topic_reply WHERE user_id = $1 UNION SELECT topic_id FROM topic_comment WHERE user_id = $1`)
	if err != nil {
		return err
	}
	works, err := p.ids(ctx, `SELECT work_id FROM galgame_rating WHERE user_id = $1 UNION SELECT work_id FROM galgame_resource WHERE user_id = $1`)
	if err != nil {
		return err
	}
	rooms, err := p.ids(ctx, `SELECT chat_room_id FROM chat_message WHERE sender_id = $1 UNION SELECT chat_room_id FROM chat_room_participant WHERE user_id = $1`)
	if err != nil {
		return err
	}

	// Interactions go before authored content: a collection item and a quiz
	// answer are the only handle on the parent whose cached counter has to be
	// recomputed, and deleting the parent first takes that handle away.
	for _, it := range interactionDeletes {
		if err := p.deleteInteractions(ctx, it); err != nil {
			return err
		}
	}
	for _, sql := range authoredDeletes {
		if err := p.exec(ctx, sql, p.userID); err != nil {
			return err
		}
	}
	if err := p.settleChatRooms(ctx, rooms); err != nil {
		return err
	}
	for _, sql := range traceDeletes {
		if err := p.exec(ctx, sql, p.userID); err != nil {
			return err
		}
	}
	for _, rc := range []struct {
		spec       recountSpec
		childTable string
		ids        []int
	}{
		{recountSpec{"topic", "reply_count", "topic_id", ""}, "topic_reply", topics},
		{recountSpec{"topic", "comment_count", "topic_id", ""}, "topic_comment", topics},
		{recountSpec{"galgame", "resource_count", "work_id", ""}, "galgame_resource", works},
	} {
		if err := p.recount(ctx, rc.spec, rc.childTable, rc.ids); err != nil {
			return err
		}
	}
	return nil
}

var authoredDeletes = []string{
	// A directory entry is shared: deleting it took every other user's likes,
	// favorites and tag links with it. Nothing shows who listed a site, so the
	// row goes back to the column's default owner, as the imported rows have.
	`UPDATE galgame_website SET user_id = DEFAULT WHERE user_id = $1`,
	`DELETE FROM topic WHERE user_id = $1`,
	`DELETE FROM galgame_toolset WHERE user_id = $1`,
	`DELETE FROM topic_poll WHERE user_id = $1`,
	`DELETE FROM topic_lottery WHERE user_id = $1`,
	`DELETE FROM topic_draft WHERE user_id = $1`,
	`DELETE FROM topic_subscription WHERE user_id = $1`,
	`DELETE FROM galgame_collection WHERE user_id = $1`,
	`DELETE FROM galgame_quiz WHERE user_id = $1`,
	`DELETE FROM todo WHERE user_id = $1`,
	`DELETE FROM annual_recap WHERE user_id = $1`,
	`DELETE FROM topic_reply WHERE user_id = $1`,
	`DELETE FROM topic_comment WHERE user_id = $1`,
	`DELETE FROM galgame_resource WHERE user_id = $1`,
	`DELETE FROM galgame_resource_deletion WHERE uploader_id = $1`,
	`DELETE FROM galgame_toolset_resource WHERE user_id = $1`,
	`DELETE FROM toolset_upload WHERE user_id = $1`,
	`DELETE FROM galgame_activity WHERE user_id = $1`,
	`DELETE FROM galgame_contributor WHERE user_id = $1`,
	`DELETE FROM galgame_rating_held WHERE user_id = $1`,
	`DELETE FROM user_permission_override WHERE user_id = $1`,
	`UPDATE todo SET status = 0, claimed_user_id = NULL WHERE claimed_user_id = $1 AND status = 1`,
	`DELETE FROM chat_message WHERE sender_id = $1`,
	`DELETE FROM chat_message_read_by WHERE user_id = $1`,
	`DELETE FROM chat_room_participant WHERE user_id = $1`,
}

var traceDeletes = []string{
	`DELETE FROM message WHERE sender_id = $1 OR receiver_id = $1 OR (subject_kind = 'user' AND subject_id = $1)`,
	`DELETE FROM feed_activity WHERE user_id = $1`,
	`DELETE FROM kungal_user_state WHERE user_id = $1`,
}

func (p purge) settleChatRooms(ctx context.Context, rooms []int) error {
	if len(rooms) == 0 {
		return nil
	}
	for _, sql := range []string{
		// A private room is a two-party object, so purging one party ends it.
		// Deleting only the participant row left the counterparty looking at a
		// thread whose peer resolved to nothing (rooms 1356 and 1737 survived
		// user 7152 that way), and re-opening the DM would have collided with
		// the unique index on chat_room.name.
		`DELETE FROM chat_room WHERE id = ANY($1) AND type = 'private'`,
		`UPDATE chat_room cr SET
			last_message_content = lm.content,
			last_message_time = lm.created,
			last_message_sender_id = lm.sender_id,
			last_message_sender_name = ''
		FROM (
			SELECT DISTINCT ON (chat_room_id) chat_room_id, content, created, sender_id
			FROM chat_message WHERE chat_room_id = ANY($1)
			ORDER BY chat_room_id, created DESC
		) lm
		WHERE cr.id = lm.chat_room_id`,
		`DELETE FROM chat_room WHERE id = ANY($1)
			AND NOT EXISTS (SELECT 1 FROM chat_message m WHERE m.chat_room_id = chat_room.id)`,
	} {
		if err := p.exec(ctx, sql, rooms); err != nil {
			return err
		}
	}
	return nil
}

func (p purge) deleteInteractions(ctx context.Context, it interactionDelete) error {
	parents := map[string][]int{}
	for _, rc := range it.recounts {
		if _, done := parents[rc.parentCol]; done {
			continue
		}
		ids, err := p.ids(ctx, `SELECT DISTINCT `+rc.parentCol+` FROM `+it.table+` WHERE user_id = $1`)
		if err != nil {
			return err
		}
		parents[rc.parentCol] = ids
	}
	if err := p.exec(ctx, `DELETE FROM `+it.table+` WHERE user_id = $1`, p.userID); err != nil {
		return err
	}
	for _, rc := range it.recounts {
		if err := p.recount(ctx, rc, it.table, parents[rc.parentCol]); err != nil {
			return err
		}
	}
	return nil
}

// recountSpec rebuilds one cached counter on parentTable from the rows the
// child table still holds. agg defaults to COUNT(*).
type recountSpec struct {
	parentTable string
	countCol    string
	parentCol   string
	agg         string
}

func (p purge) recount(ctx context.Context, spec recountSpec, childTable string, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	agg := spec.agg
	if agg == "" {
		agg = "COUNT(*)"
	}
	return p.exec(ctx, fmt.Sprintf(
		`UPDATE %[1]s SET %[2]s = (SELECT %[3]s FROM %[4]s WHERE %[4]s.%[5]s = %[1]s.id) WHERE %[1]s.id = ANY($1)`,
		spec.parentTable, spec.countCol, agg, childTable, spec.parentCol), ids)
}

type interactionDelete struct {
	table    string
	recounts []recountSpec
}

var interactionDeletes = []interactionDelete{
	{table: "topic_favorite", recounts: []recountSpec{{"topic", "favorite_count", "topic_id", ""}}},
	{table: "topic_upvote", recounts: []recountSpec{{"topic", "upvote_count", "topic_id", ""}}},
	{table: "topic_reaction", recounts: []recountSpec{
		{"topic", "like_count", "topic_id", "COUNT(*) FILTER (WHERE reaction = 'like')"},
		{"topic", "dislike_count", "topic_id", "COUNT(*) FILTER (WHERE reaction = 'dislike')"},
	}},
	{table: "topic_reply_reaction", recounts: []recountSpec{
		{"topic_reply", "like_count", "topic_reply_id", "COUNT(*) FILTER (WHERE reaction = 'like')"},
		{"topic_reply", "dislike_count", "topic_reply_id", "COUNT(*) FILTER (WHERE reaction = 'dislike')"},
	}},
	{table: "topic_comment_like"},
	{table: "topic_poll_vote", recounts: []recountSpec{{"topic_poll_option", "vote_count", "option_id", ""}}},
	{table: "topic_lottery_entry", recounts: []recountSpec{{"topic_lottery", "entry_count", "lottery_id", ""}}},
	{table: "galgame_like", recounts: []recountSpec{{"galgame", "like_count", "work_id", ""}}},
	{table: "galgame_post_like"},
	{table: "galgame_quiz_answer", recounts: []recountSpec{
		{"galgame_quiz", "answer_count", "quiz_id", "COUNT(*) FILTER (WHERE role = 'answerer')"},
		{"galgame_quiz", "correct_count", "quiz_id", "COUNT(*) FILTER (WHERE is_correct)"},
		{"galgame_quiz", "quality_sum", "quiz_id", "COALESCE(SUM(quality_rating), 0)"},
		{"galgame_quiz", "quality_count", "quiz_id", "COUNT(*) FILTER (WHERE quality_rating > 0)"},
	}},
	{table: "galgame_quiz_favorite", recounts: []recountSpec{{"galgame_quiz", "favorite_count", "quiz_id", ""}}},
	{table: "galgame_rating_like", recounts: []recountSpec{{"galgame_rating", "like_count", "galgame_rating_id", ""}}},
	{table: "galgame_resource_like", recounts: []recountSpec{{"galgame_resource", "like_count", "galgame_resource_id", ""}}},
	{table: "galgame_website_like", recounts: []recountSpec{{"galgame_website", "like_count", "website_id", ""}}},
	{table: "galgame_website_favorite", recounts: []recountSpec{{"galgame_website", "favorite_count", "website_id", ""}}},
	{table: "galgame_toolset_practicality"},
	{table: "galgame_toolset_contributor"},
	{table: "galgame_toolset_favorite", recounts: []recountSpec{{"galgame_toolset", "favorite_count", "toolset_id", ""}}},
}
