package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CommentRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewCommentRepository(pool *pgxpool.Pool) *CommentRepository {
	return &CommentRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *CommentRepository) FindCommentLikeStatus(ctx context.Context, userID int, commentIDs []int) (map[int]bool, error) {
	if userID == 0 || len(commentIDs) == 0 {
		return map[int]bool{}, nil
	}
	return setOf(r.q.ListLikedComments(ctx, sqlcgen.ListLikedCommentsParams{UserID: userID, CommentIds: commentIDs}))
}

func (r *CommentRepository) FindCommentByID(ctx context.Context, id int) (*model.TopicComment, error) {
	return one(r.q.GetComment(ctx, id))
}

func (r *CommentRepository) CountCommentLikes(ctx context.Context, commentID int) (int64, error) {
	return r.q.CountCommentLikes(ctx, commentID)
}

func (r *CommentRepository) SetStatus(ctx context.Context, id, status int) error {
	return r.q.SetCommentStatus(ctx, sqlcgen.SetCommentStatusParams{Status: status, ID: id})
}

func (r *CommentRepository) UpdateCommentBody(ctx context.Context, commentID int, body string, edited time.Time) error {
	return r.q.EditComment(ctx, sqlcgen.EditCommentParams{Content: body, Edited: &edited, ID: commentID})
}

type CommentListRow = sqlcgen.ListCommentsOfRepliesRow

func (r *CommentRepository) ListByReplyIDs(ctx context.Context, replyIDs []int) ([]CommentListRow, error) {
	if len(replyIDs) == 0 {
		return []CommentListRow{}, nil
	}
	return r.q.ListCommentsOfReplies(ctx, replyIDs)
}

func (r *CommentRepository) FindVisibleCommentRow(ctx context.Context, id int) (*CommentListRow, error) {
	row, err := r.q.GetVisibleComment(ctx, id)
	return one(CommentListRow(row), err)
}
