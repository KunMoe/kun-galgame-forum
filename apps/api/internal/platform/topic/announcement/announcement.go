// Package announcement posts an operator's notice as a topic. It goes around
// createTopic on purpose: that path spends the author's daily quota and pays a
// publish reward, and neither belongs to a notice.
package announcement

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"kun-galgame-api/internal/infrastructure/markdown"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrPosted = errors.New("announcement: this author already has a topic with that title")

type Draft struct {
	AuthorID int
	Category string
	Section  string
	Title    string
	Body     string
}

// Post answers the new topic's id.
func Post(ctx context.Context, pool *pgxpool.Pool, d Draft) (int, error) {
	title := strings.TrimSpace(d.Title)
	body := markdown.NormalizeStoredContent(strings.TrimSpace(d.Body))
	if title == "" || body == "" {
		return 0, errors.New("announcement: it needs a title and a body")
	}
	topic := model.Topic{
		AccessScope: "public",
		Title:       title,
		Content:     body,
		Category:    d.Category,
		UserID:      d.AuthorID,
		CoverImages: model.ImageTokens{},
	}
	err := repository.NewTopicRepository(pool).InTx(ctx, func(tx *repository.Tx) error {
		posted, err := tx.HasTopicTitled(ctx, d.AuthorID, title)
		if err != nil {
			return err
		}
		if posted {
			return ErrPosted
		}
		if err := tx.CreateTopic(ctx, &topic); err != nil {
			return err
		}
		rules, err := tx.FindSectionRules(ctx, []string{d.Section})
		if err != nil {
			return err
		}
		section, ok := rules[d.Section]
		if !ok {
			return fmt.Errorf("topic section %q is missing", d.Section)
		}
		if err := tx.ReplaceSectionRelations(ctx, topic.ID, []int{section.ID}); err != nil {
			return err
		}
		return tx.WatchOwnTopic(ctx, d.AuthorID, topic.ID)
	})
	if err != nil {
		return 0, err
	}
	return topic.ID, nil
}
