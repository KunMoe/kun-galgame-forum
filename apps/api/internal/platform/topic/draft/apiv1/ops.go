package apiv1

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/collect"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/markdown"
	"kun-galgame-api/internal/platform/topic/apiv1"
	draftModel "kun-galgame-api/internal/platform/topic/draft/model"
	draftRepo "kun-galgame-api/internal/platform/topic/draft/repository"
	"kun-galgame-api/internal/platform/topic/topicrepr"
	"kun-galgame-api/pkg/problem"
)

const MaxTopicDraftsPerUser = 30

type Drafts struct {
	drafts *draftRepo.TopicDraftRepository
}

func NewDrafts(drafts *draftRepo.TopicDraftRepository) *Drafts {
	return &Drafts{drafts: drafts}
}

func (d *Drafts) ready() *problem.Problem {
	if d == nil || !d.drafts.Ready() {
		return problem.Internal(apiv1.ErrUnconfigured)
	}
	return nil
}

func draftLimitReached(limit int) *problem.Problem {
	p := problem.New(problem.CodeDraftLimitReached,
		"The caller already holds the maximum number of drafts. A draft is never overwritten, so the only way to make room is to delete one.")
	p.SetExtension("limit", limit)
	return p
}

type listTopicDraftsInput struct {
	collect.Page
}

type listTopicDraftsOutput struct {
	Body repr.List[TopicDraftSummary]
}

type topicDraftInput struct {
	DraftID string `path:"draft_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Draft id."`
}

type topicDraftOutput struct {
	Body TopicDraft
}

type createTopicDraftInput struct {
	Body TopicDraftCreate
}

type createTopicDraftOutput struct {
	Location string `header:"Location" format:"uri-reference" maxLength:"64" doc:"Absolute path of the new draft, such as /api/v1/me/topic-drafts/412."`
	Body     TopicDraft
}

type deleteTopicDraftOutput struct{}

const draftSort = "updated_desc"

func draftFingerprint(userID int) string {
	return collect.Fingerprint("topic_drafts", strconv.Itoa(userID))
}

func parseDraftPos(keys []string) (*draftRepo.DraftKeysetPos, *problem.Problem) {
	if keys == nil {
		return nil, nil
	}
	if len(keys) != 2 {
		return nil, httpapi.InvalidCursor()
	}
	updated, err := time.Parse(time.RFC3339Nano, keys[0])
	if err != nil {
		return nil, httpapi.InvalidCursor()
	}
	id, err := strconv.Atoi(keys[1])
	if err != nil || id <= 0 {
		return nil, httpapi.InvalidCursor()
	}
	return &draftRepo.DraftKeysetPos{Updated: updated, ID: id}, nil
}

func (d *Drafts) listTopicDrafts(ctx context.Context, in *listTopicDraftsInput) (*listTopicDraftsOutput, error) {
	if prob := d.ready(); prob != nil {
		return nil, prob
	}
	user := httpapi.User(ctx)
	if user == nil {
		return nil, httpapi.NotFound()
	}
	fp := draftFingerprint(user.ID)
	keys, curErr := collect.DecodeCursor(in.Cursor, draftSort, fp)
	if curErr != nil {
		return nil, curErr
	}
	pos, posErr := parseDraftPos(keys)
	if posErr != nil {
		return nil, posErr
	}
	limit := in.Limit
	if limit <= 0 {
		limit = collect.DefaultLimit
	}

	rows, err := d.drafts.FindKeysetForUser(ctx, user.ID, limit+1, pos)
	if err != nil {
		return nil, problem.Internal(err)
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	items := make([]TopicDraftSummary, len(rows))
	for i, row := range rows {
		items[i] = TopicDraftSummary{
			Object:    "topic_draft_summary",
			ID:        repr.ID(row.ID),
			Title:     row.Title,
			Summary:   row.Summary,
			CreatedAt: repr.Timestamp(row.CreatedAt),
			UpdatedAt: repr.Timestamp(row.UpdatedAt),
		}
	}
	var next *string
	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		cur := collect.EncodeCursor(draftSort, fp,
			last.UpdatedAt.UTC().Format(time.RFC3339Nano), strconv.Itoa(last.ID))
		next = &cur
	}
	return &listTopicDraftsOutput{Body: repr.NewList(items, next)}, nil
}

func (d *Drafts) getTopicDraft(ctx context.Context, in *topicDraftInput) (*topicDraftOutput, error) {
	draft, prob := d.ownDraft(ctx, in.DraftID)
	if prob != nil {
		return nil, prob
	}
	body, err := mapDraft(draft)
	if err != nil {
		return nil, problem.Internal(err)
	}
	return &topicDraftOutput{Body: body}, nil
}

func (d *Drafts) createTopicDraft(ctx context.Context, in *createTopicDraftInput) (*createTopicDraftOutput, error) {
	if prob := d.ready(); prob != nil {
		return nil, prob
	}
	user := httpapi.User(ctx)
	if user == nil {
		return nil, httpapi.NotFound()
	}

	content := markdown.NormalizeStoredContent(in.Body.ContentMarkdown)
	if strings.TrimSpace(in.Body.Title) == "" && strings.TrimSpace(content) == "" {
		min := 1
		return nil, httpapi.ValidationFailed(problem.AtPointer("/content_markdown", problem.ReasonRequired,
			"a draft needs a title or a body; both were blank after trimming whitespace",
			&problem.FieldParams{MinLength: &min}))
	}

	count, err := d.drafts.CountByUser(ctx, user.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	if count >= MaxTopicDraftsPerUser {
		return nil, draftLimitReached(MaxTopicDraftsPerUser)
	}

	category := ""
	if in.Body.Category != nil {
		category = *in.Body.Category
	}
	sections := draftModel.StringSlice{}
	if len(in.Body.Sections) > 0 {
		if key, ok := topicrepr.NormalizeSectionKey(string(in.Body.Sections[0])); ok {
			sections = append(sections, key)
		}
	}
	miniApps, err := encodeDraftMiniApps(in.Body.Polls, in.Body.Lotteries)
	if err != nil {
		return nil, problem.Internal(err)
	}
	draft := &draftModel.TopicDraft{
		UserID:               user.ID,
		Title:                in.Body.Title,
		Content:              content,
		Category:             category,
		Sections:             sections,
		CoverImages:          apiv1.CoversFromHashes(in.Body.CoverImageHashes),
		IsNSFW:               in.Body.IsNSFW,
		IsEntityCoverBlurred: in.Body.IsEntityCoverBlurred,
		Polls:                miniApps.polls,
		Lotteries:            miniApps.lotteries,
		PrizeImageHashes:     miniApps.prizeImages,
	}
	if err := d.drafts.Create(ctx, draft); err != nil {
		return nil, problem.Internal(err)
	}
	body, err := mapDraft(draft)
	if err != nil {
		return nil, problem.Internal(err)
	}
	return &createTopicDraftOutput{
		Location: "/api/v1/me/topic-drafts/" + strconv.Itoa(draft.ID),
		Body:     body,
	}, nil
}

func (d *Drafts) deleteTopicDraft(ctx context.Context, in *topicDraftInput) (*deleteTopicDraftOutput, error) {
	if prob := d.ready(); prob != nil {
		return nil, prob
	}
	user := httpapi.User(ctx)
	if user == nil {
		return nil, httpapi.NotFound()
	}
	id, ok := repr.ParsePathID(in.DraftID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	n, err := d.drafts.DeleteForUser(ctx, id, user.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	if n == 0 {
		return nil, httpapi.NotFound()
	}
	return &deleteTopicDraftOutput{}, nil
}

// Another user's draft is NOT_FOUND, not PERMISSION_REQUIRED: a private
// resource must not tell a stranger that its id exists.
func (d *Drafts) ownDraft(ctx context.Context, idStr string) (*draftModel.TopicDraft, *problem.Problem) {
	if prob := d.ready(); prob != nil {
		return nil, prob
	}
	user := httpapi.User(ctx)
	if user == nil {
		return nil, httpapi.NotFound()
	}
	id, ok := repr.ParsePathID(idStr)
	if !ok {
		return nil, httpapi.NotFound()
	}
	draft, err := d.drafts.GetByIDForUser(ctx, id, user.ID)
	if err != nil {
		if errors.Is(err, draftRepo.ErrNotFound) {
			return nil, httpapi.NotFound()
		}
		return nil, problem.Internal(err)
	}
	return draft, nil
}

func mapDraft(d *draftModel.TopicDraft) (TopicDraft, error) {
	var category *string
	if d.Category != "" {
		c := d.Category
		category = &c
	}
	sections := make([]topicrepr.SectionSlug, 0, len(d.Sections))
	for _, s := range d.Sections {
		sections = append(sections, topicrepr.SectionSlug(s))
	}
	hashes := make([]apiv1.ImageHash, 0, len(d.CoverImages))
	for _, token := range d.CoverImages {
		hash, _, ok := markdown.ParseContentImageRef(token)
		if !ok {
			continue
		}
		hashes = append(hashes, apiv1.ImageHash(hash))
	}
	polls, lotteries, err := decodeDraftMiniApps(d)
	if err != nil {
		return TopicDraft{}, err
	}
	return TopicDraft{
		Object:               "topic_draft",
		ID:                   repr.ID(d.ID),
		Title:                d.Title,
		ContentMarkdown:      d.Content,
		Category:             category,
		Sections:             sections,
		IsNSFW:               d.IsNSFW,
		IsEntityCoverBlurred: d.IsEntityCoverBlurred,
		CoverImageHashes:     hashes,
		Polls:                polls,
		Lotteries:            lotteries,
		CreatedAt:            repr.Timestamp(d.CreatedAt),
		UpdatedAt:            repr.Timestamp(d.UpdatedAt),
	}, nil
}
