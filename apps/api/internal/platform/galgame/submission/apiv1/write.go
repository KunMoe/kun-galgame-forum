package apiv1

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/kernel"
	workapiv1 "kun-galgame-api/internal/platform/galgame/work/apiv1"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
)

type Catalog interface {
	SubmitWorkUser(ctx context.Context, token string, req catalogclient.UserWorkSubmitRequest) (*catalogclient.WorkSubmitResult, error)
	GetMyClaim(ctx context.Context, token string, workID int64) (*catalogclient.UserClaimItem, string, error)
	GetModerationClaim(ctx context.Context, token string, workID int64) (*catalogclient.UserClaimItem, string, error)
	PatchMyClaim(ctx context.Context, token string, workID int64, state, ifMatch string) (*catalogclient.UserClaimItem, string, error)
	DecideClaim(ctx context.Context, token string, workID int64, decision, note, ifMatch string) (*catalogclient.ClaimDecision, error)
	DeleteMyClaim(ctx context.Context, token string, workID int64, ifMatch string) error
	MyClaims(ctx context.Context, token string, f catalogclient.UserClaimFilter) (*catalogclient.UserClaimPage, error)
	ListModerationClaims(ctx context.Context, token string, f catalogclient.UserClaimFilter) (*catalogclient.UserClaimPage, error)
	CreateMyProposal(ctx context.Context, token string, req catalogclient.UserEditCreateRequest, idempotencyKey string) (*catalogclient.EditProposal, string, error)
	DecideProposal(ctx context.Context, token string, id int64, decision, note, ifMatch string) (string, error)
	EditSnapshotUser(ctx context.Context, token, entityType string, entityID int64) (map[string]any, error)
}

var claimStates = map[string]bool{
	"live": true, "draft": true, "pending": true, "declined": true, "hidden": true,
}

type submissionCall struct {
	user  *middleware.UserInfo
	token string
	cat   Catalog
}

func (s *Service) submissionCall(ctx context.Context) (*submissionCall, *problem.Problem) {
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return nil, p
	}
	cat := s.catalog
	if cat == nil {
		return nil, problem.Unavailable(kernel.ErrUnconfigured)
	}
	return &submissionCall{user: user, token: token, cat: cat}, nil
}

func (s *Service) createWorkSubmission(ctx context.Context, in *createWorkSubmissionInput) (*createWorkSubmissionOutput, error) {
	c, p := s.submissionCall(ctx)
	if p != nil {
		return nil, p
	}
	mint, p := buildMint(in.Body)
	if p != nil {
		return nil, p
	}
	text := gate.ComposeText(mint.text...)
	verdict, p := s.checkContributionText(ctx, text, c.user.ID)
	if p != nil {
		return nil, p
	}
	res, err := c.cat.SubmitWorkUser(ctx, c.token, catalogclient.UserWorkSubmitRequest{
		Fields: mint.fields, Released: mint.released,
		ConfirmDuplicates: in.Body.IsDuplicateConfirmed, IdempotencyKey: httpapi.IdempotencyKey(ctx),
	})
	if err != nil {
		return nil, kernel.UpstreamProblemAt(err, true, submissionPointer)
	}
	workID := int(res.WorkID)
	sc := submissionContext{axes: submissionAxes{isNSFW: in.Body.IsNSFW, rating: in.Body.ContentRating}}
	if s.Store.Ready() {
		if err := s.Store.SubmitLocal(ctx, workID, c.user.ID); err != nil {
			slog.Warn("submit: failed to record local creator", "work_id", workID, "err", err)
		} else {
			sc.creator = c.user.ID
		}
	}
	attached := in.Body.BannerHash == "" || s.attachBanner(ctx, c, res.WorkID, in.Body.BannerHash)
	if s.scan != nil {
		s.scan.ScanBg(gate.SubjectKindGalgame, string(repr.ID(workID)), text, int64(c.user.ID), verdict.Skipped)
	}
	// Catalog's mint answers only {id, state}, and its ETag is hashed over that
	// partial record, so it never matches what a PATCH checks. The claim is
	// read back instead; without it the 201 carries no ETag rather than a
	// wrong one.
	held := catalogclient.UserClaimItem{WorkID: res.WorkID, DisplayName: mint.display, ClaimState: res.ClaimState}
	body, etag := s.settle(ctx, c, func() (*catalogclient.UserClaimItem, string, error) {
		return c.cat.GetMyClaim(ctx, c.token, res.WorkID)
	}, held, false, true, sc)
	return &createWorkSubmissionOutput{
		Location: "/api/v1/work-submissions/" + string(body.ID),
		ETag:     etag,
		Body:     WorkSubmissionCreated{WorkSubmission: body, HasBannerAttached: attached},
	}, nil
}

// Approving a submission moves the claim state and nothing else, so a banner
// proposal left open here was never decided by anyone and the cover never
// appeared. The submitter owns the work, so the proposal is merged here.
//
// A cover element takes image_hash, kind, portrait_pinned, sexual and violence
// and nothing else: the first version also sent sort_order, source and
// source_key, catalog refused every one, and no submission banner reached
// production before 2026-08.
func (s *Service) attachBanner(ctx context.Context, c *submissionCall, workID int64, hash string) bool {
	prop, etag, err := c.cat.CreateMyProposal(ctx, c.token, catalogclient.UserEditCreateRequest{
		EntityType: catalogclient.EntityTypeWork, EntityID: workID,
		Patch: map[string]any{"catalog.work.covers": []any{map[string]any{"image_hash": hash}}},
		Note:  "Banner uploaded with the submission",
	}, "")
	if err != nil {
		slog.Error("submit: banner attach failed, submission stands without cover", "work_id", workID, "err", err)
		return false
	}
	if prop.Status == "merged" {
		return true
	}
	to, err := c.cat.DecideProposal(ctx, c.token, prop.ID, "merge", "", etag)
	if err != nil {
		slog.Error("submit: banner proposal merge failed, submission stands without cover",
			"work_id", workID, "proposal_id", prop.ID, "err", err)
		return false
	}
	if to != "merged" {
		slog.Error("submit: banner proposal closed without merging, submission stands without cover",
			"work_id", workID, "proposal_id", prop.ID, "to_state", to)
		return false
	}
	return true
}

func (s *Service) getWorkSubmission(ctx context.Context, in *workSubmissionIDInput) (*workSubmissionOutput, error) {
	c, p := s.submissionCall(ctx)
	if p != nil {
		return nil, p
	}
	workID, ok := kernel.ParseWorkID(in.WorkID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	item, _, owner, err := s.readSubmission(ctx, c, int64(workID))
	if err != nil {
		return nil, err
	}
	sc, err := s.readSubmissionContext(ctx, c, int64(workID))
	if err != nil {
		return nil, err
	}
	body, p := s.toWorkSubmission(ctx, c.user, *item, owner, sc)
	if p != nil {
		return nil, p
	}
	return &workSubmissionOutput{ETag: body.ClaimVersion, Body: body}, nil
}

func (s *Service) readSubmission(ctx context.Context, c *submissionCall, workID int64) (*catalogclient.UserClaimItem, string, bool, error) {
	item, etag, err := c.cat.GetMyClaim(ctx, c.token, workID)
	if err == nil {
		return item, etag, true, nil
	}
	if !UpstreamNotFound(err) || !c.user.Can(perm.GalgameClaimReview) {
		return nil, "", false, kernel.UpstreamProblem(err, false)
	}
	item, etag, err = c.cat.GetModerationClaim(ctx, c.token, workID)
	if err != nil {
		return nil, "", false, kernel.UpstreamProblem(err, false)
	}
	return item, etag, false, nil
}

func UpstreamNotFound(err error) bool {
	if errors.Is(err, catalogclient.ErrNotFound) {
		return true
	}
	var api *catalogclient.UserAPIError
	if !errors.As(err, &api) {
		return false
	}
	return api.Status == http.StatusNotFound ||
		api.Status == http.StatusForbidden && (api.ProblemCode == "CLAIM_NOT_OWNED" || api.ProblemCode == "TENANT_MISMATCH")
}

// settle answers a write catalog has already accepted, so nothing after the
// write may fail it: a 5xx there turned a reviewer's retry into a 409 and a
// submitter's retry into a second mint with a second cover proposal. The
// claim is read back when it can be; otherwise the answer is what the write
// itself returned.
func (s *Service) settle(
	ctx context.Context,
	c *submissionCall,
	reread func() (*catalogclient.UserClaimItem, string, error),
	held catalogclient.UserClaimItem,
	vouched bool,
	owner bool,
	sc submissionContext,
) (WorkSubmission, string) {
	item := held
	got, _, err := reread()
	switch {
	case err != nil:
		slog.Warn("galgame submissions: write landed, read-back failed; answering from the write",
			"work_id", held.WorkID, "upstream_status", kernel.UpstreamStatus(err), "err", err)
	case !claimStates[got.ClaimState]:
		slog.Warn("galgame submissions: write landed, read-back state not in the vocabulary; answering from the write",
			"work_id", held.WorkID, "value", got.ClaimState)
	default:
		item, vouched = *got, true
	}
	refs, p := s.LookupUserRefs(ctx, []int{int(item.LastActorUID), sc.creator})
	if p != nil {
		slog.Warn("galgame submissions: write landed, user lookup failed; answering with deleted-user refs",
			"work_id", held.WorkID, "err", p)
		refs = map[int]repr.UserRef{}
	}
	body := buildWorkSubmission(c.user, item, owner, sc, refs)
	if !vouched {
		body.ClaimVersion = ""
	}
	return body, body.ClaimVersion
}

var reviewerTargets = map[string]bool{"live": true, "declined": true, "hidden": true, "unban": true}

func (s *Service) updateWorkSubmission(ctx context.Context, in *updateWorkSubmissionInput) (*workSubmissionOutput, error) {
	c, p := s.submissionCall(ctx)
	if p != nil {
		return nil, p
	}
	workID, ok := kernel.ParseWorkID(in.WorkID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	id := int64(workID)
	target := in.Body.State
	if !reviewerTargets[target] {
		cur, curETag, err := c.cat.GetMyClaim(ctx, c.token, id)
		if err != nil {
			return nil, kernel.UpstreamProblem(err, false)
		}
		ifMatch, p := claimPrecondition(in.IfMatch, *cur, curETag)
		if p != nil {
			return nil, p
		}
		upstream, allowed := submitterMove(cur.ClaimState, target)
		if upstream == "" {
			return nil, invalidTransition("claim", cur.ClaimState, allowed)
		}
		sc, err := s.readSubmissionContext(ctx, c, id)
		if err != nil {
			return nil, err
		}
		item, etag, err := c.cat.PatchMyClaim(ctx, c.token, id, upstream, ifMatch)
		if err != nil {
			return nil, kernel.UpstreamProblem(err, true)
		}
		body, etag := s.settle(ctx, c, func() (*catalogclient.UserClaimItem, string, error) {
			return c.cat.GetMyClaim(ctx, c.token, id)
		}, *item, etag != "", true, sc)
		return &workSubmissionOutput{ETag: etag, Body: body}, nil
	}

	if !c.user.Can(perm.GalgameClaimReview) {
		return nil, permissionRequired()
	}
	note := trimmedNote(in.Body.Note)
	if target == "declined" && note == "" {
		return nil, noteRequired()
	}
	cur, curETag, err := c.cat.GetModerationClaim(ctx, c.token, id)
	if err != nil {
		return nil, kernel.UpstreamProblem(err, false)
	}
	ifMatch, p := claimPrecondition(in.IfMatch, *cur, curETag)
	if p != nil {
		return nil, p
	}
	decision, allowed := reviewerDecision(cur.ClaimState, target)
	if decision == "" {
		return nil, invalidTransition("claim", cur.ClaimState, allowed)
	}
	sc, err := s.readSubmissionContext(ctx, c, id)
	if err != nil {
		return nil, err
	}
	d, err := c.cat.DecideClaim(ctx, c.token, id, decision, note, ifMatch)
	if err != nil {
		return nil, kernel.UpstreamProblem(err, true)
	}
	held := *cur
	if d.ToState != "" {
		held.ClaimState, held.LastToState = d.ToState, d.ToState
		held.LastEventID, held.LastFromState = d.EventID, d.FromState
		held.LastReason, held.LastActorUID = optionalNote(note), int64(c.user.ID)
		held.LastEventAt = time.Now().UTC()
	}
	body, etag := s.settle(ctx, c, func() (*catalogclient.UserClaimItem, string, error) {
		return c.cat.GetModerationClaim(ctx, c.token, id)
	}, held, false, sc.creator == c.user.ID, sc)
	return &workSubmissionOutput{ETag: etag, Body: body}, nil
}

func submitterMove(current, target string) (string, []string) {
	switch current {
	case "draft", "declined":
		if target == "pending" {
			return "pending", nil
		}
		return "", []string{"pending"}
	case "pending", "live":
		if target == "draft" {
			return "withdrawn", nil
		}
		return "", []string{"draft"}
	}
	return "", nil
}

func reviewerDecision(current, target string) (string, []string) {
	var allowed []string
	switch current {
	case "pending":
		allowed = []string{"live", "declined", "hidden"}
	case "live", "draft", "declined":
		allowed = []string{"hidden"}
	case "hidden":
		allowed = []string{"unban"}
	}
	for _, a := range allowed {
		if a != target {
			continue
		}
		switch target {
		case "live":
			return "approve", nil
		case "declined":
			return "decline", nil
		case "hidden":
			return "ban", nil
		case "unban":
			return "unban", nil
		}
	}
	return "", allowed
}

func (s *Service) deleteWorkSubmission(ctx context.Context, in *workSubmissionWriteInput) (*kernel.NoContentOutput, error) {
	c, p := s.submissionCall(ctx)
	if p != nil {
		return nil, p
	}
	workID, ok := kernel.ParseWorkID(in.WorkID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	cur, curETag, err := c.cat.GetMyClaim(ctx, c.token, int64(workID))
	if err != nil {
		return nil, kernel.UpstreamProblem(err, false)
	}
	ifMatch, p := claimPrecondition(in.IfMatch, *cur, curETag)
	if p != nil {
		return nil, p
	}
	if cur.ClaimState != "draft" {
		return nil, problem.New(problem.CodeInvalidStateTransition,
			"The claim is in state "+cur.ClaimState+"; only a draft can be deleted. Withdraw it to draft first.")
	}
	// Owner-only and draft-only are catalog's checks and stay catalog's: the
	// local delete below cascades, so it runs only after the authority agreed
	// this is a disposable draft.
	if err := c.cat.DeleteMyClaim(ctx, c.token, int64(workID), ifMatch); err != nil {
		return nil, kernel.UpstreamProblem(err, true)
	}
	// The draft is gone once catalog agreed, so a failed local cleanup is
	// logged for ops, not answered: a 500 sent the user into a retry that
	// could only 404.
	if s.Store.Ready() {
		if err := s.Store.DeleteLocalDraft(ctx, workID); err != nil {
			slog.Error("delete draft: catalog draft gone, local row not cleaned", "work_id", workID, "err", err)
		}
	}
	return &kernel.NoContentOutput{}, nil
}

type submissionAxes struct {
	isNSFW bool
	rating string
}

type submissionContext struct {
	axes    submissionAxes
	creator int
}

func (s *Service) readSubmissionContext(ctx context.Context, c *submissionCall, workID int64) (submissionContext, error) {
	axes, err := s.readSubmissionAxes(ctx, c, workID)
	if err != nil {
		return submissionContext{}, err
	}
	creator, p := s.LocalCreator(ctx, int(workID))
	if p != nil {
		return submissionContext{}, p
	}
	return submissionContext{axes: axes, creator: creator}, nil
}

// A hidden work is not in catalog's public rows at all, so the review face
// reads its two axes from the edit snapshot instead.
func (s *Service) readSubmissionAxes(ctx context.Context, c *submissionCall, workID int64) (submissionAxes, error) {
	if s.Works == nil {
		return submissionAxes{}, problem.Unavailable(kernel.ErrUnconfigured)
	}
	rows, appErr := s.Works.CatalogRowsByWorkIDs(ctx, []int{int(workID)}, "names", "all")
	if appErr != nil {
		return submissionAxes{}, kernel.CatalogUnavailable(appErr)
	}
	if row, ok := rows[int(workID)]; ok {
		return submissionAxes{
			isNSFW: client.CatalogItemToBrief(ctx, &row).ContentLimit == "nsfw",
			rating: workapiv1.ContentRatingOf(row.ContentRating),
		}, nil
	}
	snap, err := c.cat.EditSnapshotUser(ctx, c.token, catalogclient.EntityTypeWork, workID)
	if err != nil {
		return submissionAxes{}, kernel.UpstreamProblem(err, false)
	}
	nsfw, _ := snap["catalog.work.display_nsfw"].(bool)
	code, _ := snap["catalog.work.content_rating"].(float64)
	return submissionAxes{isNSFW: nsfw, rating: ratingFromCode(int(code))}, nil
}

func ratingFromCode(code int) string {
	switch code {
	case 1:
		return "sensitive"
	case 2:
		return "r18"
	default:
		return "all_ages"
	}
}
