package apiv1

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/topic/apiv1"
	"kun-galgame-api/internal/platform/topic/model"
	pollModel "kun-galgame-api/internal/platform/topic/poll/model"
	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
)

func pollDeadlineInvalid() problem.FieldError {
	return problem.AtPointer("/closes_at", problem.ReasonInvalidFormat,
		"must be a real instant in RFC 3339 UTC with second precision", nil)
}

func pollUnknownOption(pointer string) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonUnknownReference,
		"the option does not belong to this poll", nil)
}

func pollTooManyPolls() *problem.Problem {
	max := model.MaxPollsPerTopic
	return httpapi.ValidationFailed(problem.AtParameter("topic_id", problem.ReasonTooManyItems,
		"this topic already holds as many polls as it may", &problem.FieldParams{MaxItems: &max}))
}

func pollOptionCount(pointer string, n int) *problem.Problem {
	switch {
	case n < pollMinOptions:
		min := pollMinOptions
		return httpapi.ValidationFailed(problem.AtPointer(pointer, problem.ReasonTooFewItems,
			"a poll keeps at least two options", &problem.FieldParams{MinItems: &min}))
	case n > pollMaxOptions:
		max := pollMaxOptions
		return httpapi.ValidationFailed(problem.AtPointer(pointer, problem.ReasonTooManyItems,
			"a poll holds at most twenty options", &problem.FieldParams{MaxItems: &max}))
	default:
		return nil
	}
}

// The schema's own maxLength is the raw value (K19); this is the trim that
// happens after it, so a label of only whitespace is TOO_SHORT and not a blank
// option in the database.
func trimPollTexts(options []PollOptionCreate, pointerPrefix string) ([]string, *problem.Problem) {
	out := make([]string, len(options))
	for i, opt := range options {
		text := strings.TrimSpace(opt.Text)
		if text == "" {
			return nil, httpapi.ValidationFailed(apiv1.TooShort(fmt.Sprintf("%s/%d/text", pointerPrefix, i)))
		}
		out[i] = text
	}
	return out, nil
}

func parsePollDeadline(d PollDeadline) (*time.Time, *problem.Problem) {
	if !d.Present || d.Value == nil {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, string(*d.Value))
	if err != nil {
		return nil, httpapi.ValidationFailed(pollDeadlineInvalid())
	}
	utc := t.UTC()
	return &utc, nil
}

type pollChoiceBounds struct {
	min int
	max int
}

func resolvePollChoice(choiceType string, min, max *int, optionCount int) (pollChoiceBounds, *problem.Problem) {
	if choiceType == "single" {
		return pollChoiceBounds{min: 1, max: 1}, nil
	}
	bounds := pollChoiceBounds{min: 1, max: optionCount}
	if min != nil {
		bounds.min = *min
	}
	if max != nil {
		bounds.max = *max
	}
	if bounds.max > optionCount {
		limit := float64(optionCount)
		return bounds, httpapi.ValidationFailed(problem.AtPointer("/max_choice", problem.ReasonOutOfRange,
			"must not ask for more options than the poll holds", &problem.FieldParams{Maximum: &limit}))
	}
	if bounds.min > bounds.max {
		return bounds, httpapi.ValidationFailed(problem.AtPointer("/min_choice", problem.ReasonInconsistentWith,
			"/max_choice", nil))
	}
	return bounds, nil
}

func pollModerationText(title, description string, optionTexts []string) string {
	parts := make([]string, 0, 2+len(optionTexts))
	parts = append(parts, title, description)
	parts = append(parts, optionTexts...)
	return gate.ComposeText(parts...)
}

func (p *Polls) createPoll(ctx context.Context, in *createPollInput) (*createPollOutput, error) {
	if prob := p.ready(); prob != nil {
		return nil, prob
	}
	topic, user, prob := p.reads.VisibleTopic(ctx, in.TopicID)
	if prob != nil {
		return nil, prob
	}
	if user.ID != topic.UserID && !user.Can(perm.PollCreateAny) {
		return nil, httpapi.PermissionRequired()
	}
	count, err := p.polls.CountByTopicID(ctx, topic.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	if count >= int64(model.MaxPollsPerTopic) {
		return nil, pollTooManyPolls()
	}

	title := strings.TrimSpace(in.Body.Title)
	if title == "" {
		return nil, httpapi.ValidationFailed(apiv1.TooShort("/title"))
	}
	description := ""
	if in.Body.Description != nil {
		description = strings.TrimSpace(*in.Body.Description)
	}
	texts, prob := trimPollTexts(in.Body.Options, "/options")
	if prob != nil {
		return nil, prob
	}
	deadline, prob := parsePollDeadline(in.Body.ClosesAt)
	if prob != nil {
		return nil, prob
	}
	bounds, prob := resolvePollChoice(string(in.Body.ChoiceType), in.Body.MinChoice, in.Body.MaxChoice, len(texts))
	if prob != nil {
		return nil, prob
	}

	moderation := pollModerationText(title, description, texts)
	verdict, prob := p.rejectContent(ctx, moderation, user.ID)
	if prob != nil {
		return nil, prob
	}

	row := &pollModel.TopicPoll{
		Title:            title,
		Description:      description,
		Type:             string(in.Body.ChoiceType),
		MinChoice:        bounds.min,
		MaxChoice:        bounds.max,
		Deadline:         deadline,
		ResultVisibility: string(in.Body.ResultVisibility),
		IsAnonymous:      in.Body.IsAnonymous != nil && *in.Body.IsAnonymous,
		CanChangeVote:    in.Body.CanChangeVote == nil || *in.Body.CanChangeVote,
		TopicID:          topic.ID,
		UserID:           user.ID,
	}
	var pollID int
	err = p.polls.InTx(ctx, func(tx *pollRepo.Tx) error {
		id, _, err := tx.InsertPoll(ctx, row)
		if err != nil {
			return err
		}
		pollID = id
		if err := tx.InsertPollOptions(ctx, id, texts); err != nil {
			return err
		}
		return tx.TouchStatusUpdateTime(ctx, topic.ID, time.Now(), p.reads.BumpCutoff())
	})
	if err != nil {
		return nil, problem.Internal(err)
	}
	p.scanPoll(verdict, pollID, user.ID, moderation)

	out, herr := p.reloadOut(ctx, topic, pollID, user)
	if herr != nil {
		return nil, herr
	}
	return &createPollOutput{
		Location: "/api/v1/polls/" + strconv.Itoa(pollID),
		Body:     out.Body,
	}, nil
}

type plannedOption struct {
	text   string
	stored *pollModel.TopicPollOption
}

func (o plannedOption) newLabel() bool {
	return o.stored == nil || o.stored.Text != o.text
}

type pollOptionPlan struct {
	final  []plannedOption
	remove []int
}

func keptOptions(stored []pollModel.TopicPollOption) pollOptionPlan {
	plan := pollOptionPlan{final: make([]plannedOption, len(stored))}
	for i := range stored {
		plan.final[i] = plannedOption{text: stored[i].Text, stored: &stored[i]}
	}
	return plan
}

func indexOptions(stored []pollModel.TopicPollOption) map[int]*pollModel.TopicPollOption {
	byID := make(map[int]*pollModel.TopicPollOption, len(stored))
	for i := range stored {
		byID[stored[i].ID] = &stored[i]
	}
	return byID
}

func refuseRelabel(opt *pollModel.TopicPollOption, text, pointer string, relabelVoted bool) *problem.Problem {
	if opt.VoteCount > 0 && opt.Text != text && !relabelVoted {
		return httpapi.ValidationFailed(problem.AtPointer(pointer, problem.ReasonImmutable,
			"an option that already holds votes keeps its label", nil))
	}
	return nil
}

func planPollOptions(stored []pollModel.TopicPollOption, body PollPatch, relabelVoted bool) (pollOptionPlan, *problem.Problem) {
	switch {
	case body.Options != nil && body.OptionChanges != nil:
		return pollOptionPlan{}, httpapi.ValidationFailed(problem.AtPointer("/options", problem.ReasonInconsistentWith,
			"/option_changes", nil))
	case body.Options != nil:
		return planOptionList(stored, body.Options, relabelVoted)
	case body.OptionChanges != nil:
		return planOptionChanges(stored, body.OptionChanges, relabelVoted)
	default:
		return keptOptions(stored), nil
	}
}

func planOptionList(stored []pollModel.TopicPollOption, list []PollOptionEdit, relabelVoted bool) (pollOptionPlan, *problem.Problem) {
	byID := indexOptions(stored)
	kept := map[int]bool{}
	var plan pollOptionPlan
	for i, entry := range list {
		pointer := fmt.Sprintf("/options/%d", i)
		text := strings.TrimSpace(entry.Text)
		if text == "" {
			return plan, httpapi.ValidationFailed(apiv1.TooShort(pointer + "/text"))
		}
		if entry.OptionID == nil {
			plan.final = append(plan.final, plannedOption{text: text})
			continue
		}
		id, ok := repr.ParseID(*entry.OptionID)
		opt, known := byID[id]
		if !ok || !known {
			return plan, httpapi.ValidationFailed(pollUnknownOption(pointer + "/option_id"))
		}
		if kept[id] {
			return plan, httpapi.ValidationFailed(problem.AtPointer(pointer+"/option_id", problem.ReasonDuplicateItem,
				"duplicate of an earlier item", nil))
		}
		kept[id] = true
		if prob := refuseRelabel(opt, text, pointer+"/text", relabelVoted); prob != nil {
			return plan, prob
		}
		plan.final = append(plan.final, plannedOption{text: text, stored: opt})
	}
	for _, opt := range stored {
		if !kept[opt.ID] {
			plan.remove = append(plan.remove, opt.ID)
		}
	}
	return plan, pollOptionCount("/options", len(plan.final))
}

func planOptionChanges(stored []pollModel.TopicPollOption, changes *PollOptionChanges, relabelVoted bool) (pollOptionPlan, *problem.Problem) {
	byID := indexOptions(stored)
	var plan pollOptionPlan
	added, prob := trimPollTexts(changes.Add, "/option_changes/add")
	if prob != nil {
		return plan, prob
	}
	labels := map[int]string{}
	for i, u := range changes.Update {
		pointer := fmt.Sprintf("/option_changes/update/%d", i)
		id, ok := repr.ParseID(u.OptionID)
		opt, known := byID[id]
		if !ok || !known {
			return plan, httpapi.ValidationFailed(pollUnknownOption(pointer + "/option_id"))
		}
		text := strings.TrimSpace(u.Text)
		if text == "" {
			return plan, httpapi.ValidationFailed(apiv1.TooShort(pointer + "/text"))
		}
		if prob := refuseRelabel(opt, text, pointer+"/text", relabelVoted); prob != nil {
			return plan, prob
		}
		labels[id] = text
	}
	removed := map[int]bool{}
	for i, raw := range changes.Remove {
		id, ok := repr.ParseID(raw)
		if _, known := byID[id]; !ok || !known {
			return plan, httpapi.ValidationFailed(pollUnknownOption(fmt.Sprintf("/option_changes/remove/%d", i)))
		}
		removed[id] = true
		plan.remove = append(plan.remove, id)
	}
	for i := range stored {
		opt := &stored[i]
		if removed[opt.ID] {
			continue
		}
		text := opt.Text
		if label, ok := labels[opt.ID]; ok {
			text = label
		}
		plan.final = append(plan.final, plannedOption{text: text, stored: opt})
	}
	for _, text := range added {
		plan.final = append(plan.final, plannedOption{text: text})
	}
	return plan, pollOptionCount("/option_changes", len(plan.final))
}

func (p *Polls) writeOptionPlan(ctx context.Context, tx *pollRepo.Tx, pollID int, plan pollOptionPlan) ([]pollRepo.DroppedVote, error) {
	dropped, err := tx.DeletePollOptions(ctx, pollID, plan.remove)
	if err != nil {
		return nil, err
	}
	for i, opt := range plan.final {
		switch {
		case opt.stored == nil:
			if err := tx.InsertPollOption(ctx, pollID, i, opt.text); err != nil {
				return nil, err
			}
		case opt.stored.Text != opt.text || opt.stored.Position != i:
			if err := tx.UpdatePollOption(ctx, opt.stored.ID, i, opt.text); err != nil {
				return nil, err
			}
		}
	}
	return dropped, nil
}

func (p *Polls) updatePoll(ctx context.Context, in *updatePollInput) (*pollOutput, error) {
	poll, topic, user, prob := p.visiblePoll(ctx, in.PollID)
	if prob != nil {
		return nil, prob
	}
	if !capsForPoll(topic, poll, user).Edit {
		return nil, httpapi.PermissionRequired()
	}
	stored, err := p.polls.FindOptionsByPollID(ctx, poll.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	totals, err := p.polls.PollTotals(ctx, []int{poll.ID})
	if err != nil {
		return nil, problem.Internal(err)
	}
	hasVotes := len(totals) > 0 && totals[0].TotalVoteCount > 0

	body := in.Body
	fields := map[string]any{}
	title := poll.Title
	if body.Title != nil {
		title = strings.TrimSpace(*body.Title)
		if title == "" {
			return nil, httpapi.ValidationFailed(apiv1.TooShort("/title"))
		}
		fields["title"] = title
	}
	description := poll.Description
	if body.Description != nil {
		description = strings.TrimSpace(*body.Description)
		fields["description"] = description
	}
	choiceType := poll.Type
	if body.ChoiceType != nil {
		choiceType = string(*body.ChoiceType)
		// Votes already cast in a multiple-choice poll stay in the table, so a
		// poll flipped to single would keep voters holding three options.
		if hasVotes && choiceType != poll.Type {
			return nil, httpapi.ValidationFailed(problem.AtPointer("/choice_type", problem.ReasonImmutable,
				"a poll that already holds votes keeps its choice type", nil))
		}
		fields["type"] = choiceType
	}
	if body.IsAnonymous != nil {
		// Those votes were cast under a promise of anonymity, and the vote log
		// would name every one of them.
		if hasVotes && poll.IsAnonymous && !*body.IsAnonymous {
			return nil, httpapi.ValidationFailed(problem.AtPointer("/is_anonymous", problem.ReasonImmutable,
				"an anonymous poll that already holds votes cannot be made public", nil))
		}
		fields["is_anonymous"] = *body.IsAnonymous
	}
	if body.CanChangeVote != nil {
		fields["can_change_vote"] = *body.CanChangeVote
	}
	if body.ResultVisibility != nil {
		fields["result_visibility"] = string(*body.ResultVisibility)
	}
	deadline := poll.Deadline
	if body.ClosesAt.Present {
		deadline, prob = parsePollDeadline(body.ClosesAt)
		if prob != nil {
			return nil, prob
		}
		fields["deadline"] = deadline
	}

	plan, prob := planPollOptions(stored, body, user.Can(perm.PollEditAny))
	if prob != nil {
		return nil, prob
	}
	count := len(plan.final)
	lo, hi := poll.MinChoice, min(poll.MaxChoice, count)
	if body.MinChoice != nil {
		lo = *body.MinChoice
	}
	if body.MaxChoice != nil {
		hi = *body.MaxChoice
	}
	bounds, prob := resolvePollChoice(choiceType, &lo, &hi, count)
	if prob != nil {
		return nil, prob
	}
	fields["min_choice"] = bounds.min
	fields["max_choice"] = bounds.max

	// K18: only the text this request submits is checked again.
	var submitted []string
	if body.Title != nil && title != poll.Title {
		submitted = append(submitted, title)
	}
	if body.Description != nil && description != poll.Description {
		submitted = append(submitted, description)
	}
	for _, opt := range plan.final {
		if opt.newLabel() {
			submitted = append(submitted, opt.text)
		}
	}
	verdict := gate.Allowed
	moderation := ""
	if len(submitted) > 0 {
		moderation = gate.ComposeText(submitted...)
		verdict, prob = p.rejectContent(ctx, moderation, poll.UserID)
		if prob != nil {
			return nil, prob
		}
	}

	err = p.polls.InTx(ctx, func(tx *pollRepo.Tx) error {
		if err := tx.UpdatePollRow(ctx, poll.ID, fields); err != nil {
			return err
		}
		dropped, err := p.writeOptionPlan(ctx, tx, poll.ID, plan)
		if err != nil {
			return err
		}
		open := deadline == nil || deadline.After(time.Now())
		return p.notifyDroppedVotes(ctx, tx, user.ID, poll, title, open, stored, dropped)
	})
	if err != nil {
		return nil, problem.Internal(err)
	}
	if moderation != "" {
		p.scanPoll(verdict, poll.ID, poll.UserID, moderation)
	}
	return p.reloadOut(ctx, topic, poll.ID, user)
}

func (p *Polls) deletePoll(ctx context.Context, in *pollInput) (*struct{}, error) {
	poll, topic, user, prob := p.visiblePoll(ctx, in.PollID)
	if prob != nil {
		return nil, prob
	}
	if !capsForPoll(topic, poll, user).Delete {
		return nil, httpapi.PermissionRequired()
	}
	err := p.polls.InTx(ctx, func(tx *pollRepo.Tx) error {
		return tx.DeletePollCascade(ctx, poll.ID)
	})
	if err != nil {
		return nil, problem.Internal(err)
	}
	return nil, nil
}
