package apiv1

import (
	"context"
	"errors"
	"strconv"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/collect"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/content"
	"kun-galgame-api/internal/platform/setting"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/internal/platform/topic/topicrepr"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
)

type Service struct {
	list     *repository.TopicListRepository
	Topics   *repository.TopicRepository
	taxonomy *repository.TopicTaxonomyRepository
	replies  *repository.ReplyRepository
	comments *repository.CommentRepository
	users    *userclient.Client
	convert  *content.Converter
	settings *setting.Store
	Cdn      string
}

func (s *Service) BumpCutoff() time.Time {
	return model.BumpCutoff(time.Now(), s.settings.Int(setting.TopicBumpWindowMonths))
}

func New(
	list *repository.TopicListRepository,
	topics *repository.TopicRepository,
	taxonomy *repository.TopicTaxonomyRepository,
	replies *repository.ReplyRepository,
	comments *repository.CommentRepository,
	users *userclient.Client,
	convert *content.Converter,
	settings *setting.Store,
	cdn string,
) *Service {
	return &Service{
		list: list, Topics: topics, taxonomy: taxonomy,
		replies: replies, comments: comments, users: users,
		convert: convert, settings: settings, Cdn: cdn,
	}
}

type listTopicsInput struct {
	collect.Page
	Sort        SortToken             `query:"sort" default:"bumped_desc"`
	Category    string                `query:"category" enum:"galgame,technique,others" maxLength:"9" doc:"Deprecated: filter by section instead. When set, only topics whose section has this legacy category."`
	IncludeNSFW bool                  `query:"include_nsfw" default:"false" doc:"When true, NSFW topics are included. Default false."`
	Section     topicrepr.SectionSlug `query:"section" doc:"When set, only topics filed under this section. A retired key filters by its successor. Omitted means every section."`
	Hidden      string                `query:"hidden_sections" enum:"include,exclude" default:"include" maxLength:"7" doc:"exclude leaves out the sections listSections marks is_hidden_from_feeds (resource-seeking and tech-help), as an all-topics feed does. Default include."`
}

type listTopicsOutput struct {
	Body repr.List[topicrepr.TopicSummary]
}

func (s *Service) listTopics(ctx context.Context, in *listTopicsInput) (*listTopicsOutput, error) {
	if s == nil {
		return nil, problem.Internal(ErrUnconfigured)
	}
	token := string(in.Sort)
	spec, ok := lookupSort(token)
	if !ok {
		return nil, problem.New(
			problem.CodeUnknownSort,
			"The sort token is not in this collection's vocabulary.",
			problem.AtParameter("sort", problem.ReasonUnknownValue, "use a sort token declared by this operation", nil),
		)
	}
	authenticated := httpapi.User(ctx) != nil
	section, _ := topicrepr.NormalizeSectionKey(string(in.Section))
	hide := in.Hidden == "exclude"
	fp := listFingerprint(spec.Token, in.Category, section, in.IncludeNSFW, authenticated)
	if hide {
		fp = collect.Fingerprint(fp, "hidden:exclude")
	}
	keys, curErr := collect.DecodeCursor(in.Cursor, spec.Token, fp)
	if curErr != nil {
		return nil, curErr
	}
	pos, posErr := parseKeysetPos(keys, spec)
	if posErr != nil {
		return nil, posErr
	}

	query := repository.KeysetQuery{
		SortKey:       spec.Key,
		Direction:     spec.Direction,
		Category:      in.Category,
		Section:       section,
		HideSections:  hide,
		IncludeNSFW:   in.IncludeNSFW,
		Authenticated: authenticated,
		Pos:           pos,
	}
	items := make([]topicrepr.TopicSummary, 0, in.Limit)
	hasMore := false
	var last model.TopicKeysetRow
	// Banned authors are dropped after the query. Reading one window per page
	// returned an empty page with a cursor on dev (views_30d_desc), which stalls
	// an infinite-scroll client, so read on until the page is full.
windows:
	for range MaxWindows {
		query.Limit = in.Limit
		rows, err := s.list.FindKeyset(ctx, query)
		if err != nil {
			return nil, problem.Internal(err)
		}
		more := len(rows) > in.Limit
		if more {
			rows = rows[:in.Limit]
		}
		rendered, p := s.summaries(ctx, rows)
		if p != nil {
			return nil, p
		}
		for i, item := range rendered {
			last = rows[i]
			if item != nil {
				items = append(items, *item)
			}
			if len(items) == in.Limit {
				hasMore = more || i < len(rows)-1
				break windows
			}
		}
		hasMore = more
		if !more {
			break
		}
		query.Pos = positionAfter(last, spec)
	}

	var next *string
	if hasMore {
		cur := collect.EncodeCursor(spec.Token, fp, encodeKeys(last, spec)...)
		next = &cur
	}
	return &listTopicsOutput{Body: repr.NewList(items, next)}, nil
}

func (s *Service) summaries(ctx context.Context, rows []model.TopicKeysetRow) ([]*topicrepr.TopicSummary, *problem.Problem) {
	ids := make([]int, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	sectionMap := map[int][]string{}
	if len(ids) > 0 {
		var err error
		if sectionMap, err = s.taxonomy.FindSectionNamesByTopicIDs(ctx, ids); err != nil {
			return nil, problem.Internal(err)
		}
	}
	miniApps, err := s.Topics.LookupMiniApps(ctx, ids)
	if err != nil {
		return nil, problem.Internal(err)
	}
	users, err := s.users.Users(ctx, userclient.CollectIDs(rows, func(r model.TopicKeysetRow) int { return r.UserID }))
	if err != nil {
		return nil, problem.Unavailable(err)
	}

	out := make([]*topicrepr.TopicSummary, len(rows))
	for i, row := range rows {
		author := repr.DeletedUserRef(row.UserID)
		if u, ok := users[row.UserID]; ok {
			if !userclient.IsRenderable(u) {
				continue
			}
			author = repr.NewUserRef(s.Cdn, u)
		}
		item, err := topicrepr.MapSummary(s.Cdn, row, author, sectionMap[row.ID], miniApps[row.ID])
		if err != nil {
			return nil, problem.Internal(err)
		}
		out[i] = &item
	}
	return out, nil
}

func positionAfter(row model.TopicKeysetRow, spec sortSpec) *repository.KeysetPos {
	return &repository.KeysetPos{ID: row.ID, SortInt: row.SortInt, SortTime: row.SortTime, TimeSort: spec.Kind == sortKindTime}
}

const MaxWindows = 5

var ErrUnconfigured = errors.New("apiv1 topics: service is not configured")

func parseKeysetPos(keys []string, spec sortSpec) (*repository.KeysetPos, *problem.Problem) {
	if keys == nil {
		return nil, nil
	}
	if len(keys) != 2 {
		return nil, httpapi.InvalidCursor()
	}
	id, err := strconv.Atoi(keys[1])
	if err != nil || id <= 0 {
		return nil, httpapi.InvalidCursor()
	}
	pos := &repository.KeysetPos{ID: id, TimeSort: spec.Kind == sortKindTime}
	if spec.Kind == sortKindTime {
		t, err := time.Parse(time.RFC3339Nano, keys[0])
		if err != nil {
			return nil, httpapi.InvalidCursor()
		}
		pos.SortTime = t
		return pos, nil
	}
	n, err := strconv.ParseInt(keys[0], 10, 64)
	if err != nil {
		return nil, httpapi.InvalidCursor()
	}
	pos.SortInt = n
	return pos, nil
}

func encodeKeys(row model.TopicKeysetRow, spec sortSpec) []string {
	id := strconv.Itoa(row.ID)
	if spec.Kind == sortKindTime {
		return []string{row.SortTime.UTC().Format(time.RFC3339Nano), id}
	}
	return []string{strconv.FormatInt(row.SortInt, 10), id}
}
