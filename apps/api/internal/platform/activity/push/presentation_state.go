package push

import (
	"context"
	"strconv"
	"strings"

	pushRepo "kun-galgame-api/internal/platform/activity/push/repository"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/pkg/userclient"
)

type presentationState struct {
	published    map[int]bool
	resources    map[int]pushRepo.ResourceRow
	ratings      map[int]pushRepo.RatingRow
	quizzes      map[int64]pushRepo.QuizRow
	quizWorks    map[int64][]int
	walkthroughs map[int64]int
	toolsets     map[int]pushRepo.ToolsetRow
	websites     map[int]pushRepo.WebsiteRow
	users        map[int]userclient.User
	catalog      map[int]client.CatalogWorkListItem
}

func (p *Presenter) loadPresentationState(ctx context.Context, keys []presentationKey) (*presentationState, error) {
	var workIDs, resIDs, ratingIDs, toolIDs, siteIDs, userIDs []int
	var quizIDs, walkthroughIDs []int64
	for _, k := range keys {
		switch {
		case k.Kind == anchorKindGame:
			if id, ok := parseStrictInt(k.ID); ok {
				workIDs = append(workIDs, id)
			}
		case k.Kind == anchorKindResource && strings.HasPrefix(k.ID, prefixResource):
			if id, ok := parseStrictInt(strings.TrimPrefix(k.ID, prefixResource)); ok {
				resIDs = append(resIDs, id)
			}
		case k.Kind == anchorKindResource && strings.HasPrefix(k.ID, prefixRating):
			if id, ok := parseStrictInt(strings.TrimPrefix(k.ID, prefixRating)); ok {
				ratingIDs = append(ratingIDs, id)
			}
		case k.Kind == anchorKindResource && strings.HasPrefix(k.ID, prefixQuiz):
			if id, ok := parseStrictInt64(strings.TrimPrefix(k.ID, prefixQuiz)); ok {
				quizIDs = append(quizIDs, id)
			}
		case k.Kind == anchorKindResource && strings.HasPrefix(k.ID, prefixWalkthrough):
			if id, ok := parseStrictInt64(strings.TrimPrefix(k.ID, prefixWalkthrough)); ok {
				walkthroughIDs = append(walkthroughIDs, id)
			}
		case k.Kind == anchorKindResource && strings.HasPrefix(k.ID, prefixToolset):
			if id, ok := parseStrictInt(strings.TrimPrefix(k.ID, prefixToolset)); ok {
				toolIDs = append(toolIDs, id)
			}
		case k.Kind == anchorKindResource && strings.HasPrefix(k.ID, prefixWebsite):
			if id, ok := parseStrictInt(strings.TrimPrefix(k.ID, prefixWebsite)); ok {
				siteIDs = append(siteIDs, id)
			}
		}
	}
	st := &presentationState{users: map[int]userclient.User{}, catalog: map[int]client.CatalogWorkListItem{}}
	var err error
	if st.resources, err = p.outbox.Resources(ctx, resIDs); err != nil {
		return nil, err
	}
	for _, r := range st.resources {
		workIDs, userIDs = append(workIDs, r.WorkID), append(userIDs, r.UserID)
	}
	if st.ratings, err = p.outbox.Ratings(ctx, ratingIDs); err != nil {
		return nil, err
	}
	for _, r := range st.ratings {
		workIDs, userIDs = append(workIDs, r.WorkID), append(userIDs, r.UserID)
	}
	if st.quizzes, err = p.outbox.Quizzes(ctx, quizIDs); err != nil {
		return nil, err
	}
	for _, r := range st.quizzes {
		userIDs = append(userIDs, r.UserID)
	}
	if st.quizWorks, err = p.outbox.QuizWorks(ctx, quizIDs); err != nil {
		return nil, err
	}
	for _, works := range st.quizWorks {
		workIDs = append(workIDs, works...)
	}
	if st.walkthroughs, err = p.outbox.WalkthroughWorks(ctx, walkthroughIDs); err != nil {
		return nil, err
	}
	for _, workID := range st.walkthroughs {
		workIDs = append(workIDs, workID)
	}
	if st.toolsets, err = p.outbox.Toolsets(ctx, toolIDs); err != nil {
		return nil, err
	}
	for _, r := range st.toolsets {
		userIDs = append(userIDs, r.UserID)
	}
	if st.websites, err = p.outbox.Websites(ctx, siteIDs); err != nil {
		return nil, err
	}
	if st.published, err = p.outbox.PublishedWorks(ctx, uniqInts(workIDs)); err != nil {
		return nil, err
	}
	catIDs := uniqInts(workIDs)
	if len(catIDs) > 0 {
		rows, appErr := p.catalog.CatalogRowsByWorkIDs(ctx, catIDs, "names,covers", "all")
		if appErr != nil {
			return nil, appErr
		}
		st.catalog = rows
	}
	uids := uniqInts(userIDs)
	if len(uids) > 0 {
		users, err := p.users.Users(ctx, uids)
		if err != nil {
			return nil, err
		}
		st.users = users
	}
	return st, nil
}

func parseStrictInt(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && n > 0 && strconv.Itoa(n) == s
}

func parseStrictInt64(s string) (int64, bool) {
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil && n > 0 && strconv.FormatInt(n, 10) == s
}

func uniqInts(ids []int) []int {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[int]struct{}, len(ids))
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
