package apiv1

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/platform/galgame/collectionrepr"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
)

type collectionIDInput struct {
	CollectionID string `path:"collection_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Catalog folder id."`
	IncludeNSFW  bool   `query:"include_nsfw" default:"false" doc:"When true, adult works are included in preview_covers. Default false."`
}

type collectionOutput struct {
	Body Collection
}

type createCollectionInput struct {
	Body collectionCreate
}

type collectionCreate struct {
	Title       string                          `json:"title" minLength:"1" maxLength:"100" doc:"Display name. 1–100 characters after trimming. Free text; never use it as a decision input."`
	Description string                          `json:"description" required:"false" maxLength:"500" doc:"Owner's note. Omitted is an empty string. Free text; never use it as a decision input."`
	Visibility  string                          `json:"visibility" enum:"private,unlisted,public" required:"true" maxLength:"8" doc:"Must be sent. There is no default."`
	IsDefault   *bool                           `json:"is_default,omitempty" doc:"When true, this collection becomes the owner's default and the previous default loses the flag. Omitted is false."`
	Tags        *[]collectionrepr.CollectionTag `json:"tag_names,omitempty" maxItems:"5" doc:"Up to 5 tags. Case-insensitive duplicates are dropped."`
}

type createCollectionOutput struct {
	Location string `header:"Location" format:"uri-reference" maxLength:"64" doc:"Absolute path of the new collection, /api/v1/collections/{collection_id}."`
	Body     Collection
}

type updateCollectionInput struct {
	CollectionID string `path:"collection_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Catalog folder id."`
	Body         collectionPatch
}

type collectionPatch struct {
	Title       *string                         `json:"title,omitempty" minLength:"1" maxLength:"100" doc:"New display name. Free text; never use it as a decision input."`
	Description *string                         `json:"description,omitempty" maxLength:"500" doc:"New note; an empty string clears it. Free text; never use it as a decision input."`
	Visibility  *string                         `json:"visibility,omitempty" enum:"private,unlisted,public" maxLength:"8" doc:"New visibility."`
	IsDefault   *bool                           `json:"is_default,omitempty" doc:"Only true is accepted. false is refused."`
	Tags        *[]collectionrepr.CollectionTag `json:"tag_names,omitempty" maxItems:"5" doc:"Replaces every tag; an empty array clears them."`
	CoverWorkID *string                         `json:"cover_work_id,omitempty" pattern:"^([1-9][0-9]{0,18})?$" maxLength:"19" doc:"A work this collection holds, as its cover. An empty string clears the pick."`
}

func (s *Service) createCollection(ctx context.Context, in *createCollectionInput) (*createCollectionOutput, error) {
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return nil, p
	}
	if s.catalog == nil {
		return nil, problem.Unavailable(kernel.ErrUnconfigured)
	}
	title := strings.TrimSpace(in.Body.Title)
	if title == "" {
		return nil, kernel.ValidationFailed(kernel.TitleTooShort())
	}
	desc := in.Body.Description
	// Only what the request actually changes is scanned. The unchanged half
	// was scanned when it was set, and reading it back to recompose the pair
	// would need a folder read this path does not otherwise make.
	verdict, p := s.checkCollectionText(ctx, gate.ComposeText(title, desc, tagText(in.Body.Tags)), user.ID)
	if p != nil {
		return nil, p
	}
	write := catalogclient.FolderWrite{Name: &title, Description: &desc, Visibility: &in.Body.Visibility, IsDefault: in.Body.IsDefault, Tags: tagStrings(in.Body.Tags)}
	folder, err := s.catalog.CreateFolderKeyed(ctx, token, write, httpapi.IdempotencyKey(ctx))
	if err != nil {
		return nil, kernel.UpstreamProblemAt(err, true, collectionPointer)
	}
	if s.scan != nil {
		s.scan.ScanBg(gate.SubjectKindGalgameCollection, string(repr.ID(int(folder.ID))), gate.ComposeText(title, desc), int64(user.ID), verdict.Skipped)
	}
	s.feedCollectionCreated(ctx, *folder, user.ID)
	col, ok, p := s.collectionOf(ctx, *folder, user, token, viewerState{}, false, 0)
	if p != nil {
		return nil, p
	}
	if !ok {
		return nil, httpapi.NotFound()
	}
	return &createCollectionOutput{
		Location: "/api/v1/collections/" + string(col.ID),
		Body:     *col,
	}, nil
}

func (s *Service) getCollection(ctx context.Context, in *collectionIDInput) (*collectionOutput, error) {
	folder, token, user, err := s.visibleFolder(ctx, in.CollectionID)
	if err != nil {
		return nil, err
	}
	vs := viewerState{following: s.viewerFollows(ctx, user, *folder)}
	col, ok, p := s.collectionOf(ctx, *folder, user, token, vs, in.IncludeNSFW, s.bumpCollectionView(ctx, folder.ID))
	if p != nil {
		return nil, p
	}
	if !ok {
		return nil, httpapi.NotFound()
	}
	col.CopiedFrom = s.collectionSource(ctx, *folder)
	return &collectionOutput{Body: *col}, nil
}

func (s *Service) updateCollection(ctx context.Context, in *updateCollectionInput) (*collectionOutput, error) {
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return nil, p
	}
	if in.Body.Title == nil && in.Body.Description == nil && in.Body.Visibility == nil && in.Body.IsDefault == nil &&
		in.Body.Tags == nil && in.Body.CoverWorkID == nil {
		return nil, kernel.ValidationFailed(problem.AtPointer("", problem.ReasonRequired, "send at least one field to change", nil))
	}
	if in.Body.Title != nil {
		title := strings.TrimSpace(*in.Body.Title)
		if title == "" {
			return nil, kernel.ValidationFailed(kernel.TitleTooShort())
		}
		in.Body.Title = &title
	}
	if in.Body.IsDefault != nil && !*in.Body.IsDefault {
		return nil, kernel.ValidationFailed(problem.AtPointer("/is_default", problem.ReasonNotAllowedValue, "false is not accepted", nil))
	}
	folderID, ok := parseCollectionID(in.CollectionID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	if s.catalog == nil {
		return nil, problem.Unavailable(kernel.ErrUnconfigured)
	}
	moderationText := gate.ComposeText(derefOr(in.Body.Title, ""), derefOr(in.Body.Description, ""), tagText(in.Body.Tags))
	verdict, p := s.checkCollectionText(ctx, moderationText, user.ID)
	if p != nil {
		return nil, p
	}
	write := catalogclient.FolderWrite{
		Name: in.Body.Title, Description: in.Body.Description,
		Visibility: in.Body.Visibility, IsDefault: in.Body.IsDefault,
		Tags: tagStrings(in.Body.Tags), CoverWorkID: in.Body.CoverWorkID,
	}
	mine, err := s.catalog.MyFolder(ctx, token, folderID)
	if err == nil {
		updated, pErr := s.catalog.PatchFolder(ctx, token, folderID, write)
		if pErr != nil {
			return nil, kernel.UpstreamProblemAt(pErr, true, collectionPointer)
		}
		if s.scan != nil && moderationText != "" {
			s.scan.ScanBg(gate.SubjectKindGalgameCollection, in.CollectionID, moderationText, int64(mine.OwnerUID), verdict.Skipped)
		}
		if updated.Visibility != catalogclient.FolderVisibilityPublic {
			s.feedCollectionWithdrawn(ctx, folderID)
		}
		col, ok, p := s.collectionOf(ctx, *updated, user, token, viewerState{}, false, s.collectionViews(ctx, []int64{updated.ID})[updated.ID])
		if p != nil {
			return nil, p
		}
		if !ok {
			return nil, httpapi.NotFound()
		}
		return &collectionOutput{Body: *col}, nil
	}
	if errors.Is(err, catalogclient.ErrInsufficientScope) {
		return nil, kernel.UpstreamProblem(err, false)
	}
	if !errors.Is(err, catalogclient.ErrNotFound) {
		return nil, kernel.UpstreamProblem(err, false)
	}
	if !user.Can(perm.CollectionEditAny) {
		return nil, httpapi.NotFound()
	}
	if in.Body.IsDefault != nil {
		return nil, httpapi.NotFound()
	}
	if in.Body.Title == nil && in.Body.Description == nil && in.Body.Visibility == nil {
		return nil, kernel.ValidationFailed(problem.AtPointer("", problem.ReasonNotAllowedValue,
			"staff may change only title, description and visibility of someone else's collection", nil))
	}
	updated, pErr := s.catalog.ModeratePatchFolder(ctx, token, folderID, catalogclient.FolderWrite{
		Name: in.Body.Title, Description: in.Body.Description, Visibility: in.Body.Visibility,
	})
	if pErr != nil {
		return nil, kernel.UpstreamProblem(pErr, false)
	}
	if s.scan != nil && moderationText != "" {
		s.scan.ScanBg(gate.SubjectKindGalgameCollection, in.CollectionID, moderationText, int64(updated.OwnerUID), verdict.Skipped)
	}
	if updated.Visibility != catalogclient.FolderVisibilityPublic {
		s.feedCollectionWithdrawn(ctx, folderID)
	}
	col, ok, p := s.collectionOf(ctx, *updated, user, token, viewerState{}, false, s.collectionViews(ctx, []int64{updated.ID})[updated.ID])
	if p != nil {
		return nil, p
	}
	if !ok {
		return nil, httpapi.NotFound()
	}
	return &collectionOutput{Body: *col}, nil
}

func (s *Service) deleteCollection(ctx context.Context, in *collectionIDInput) (*kernel.NoContentOutput, error) {
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return nil, p
	}
	folderID, ok := parseCollectionID(in.CollectionID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	if s.catalog == nil {
		return nil, problem.Unavailable(kernel.ErrUnconfigured)
	}
	mine, err := s.catalog.MyFolder(ctx, token, folderID)
	if err == nil {
		if mine.IsDefault {
			return nil, problem.New(problem.CodeInvalidStateTransition, "The default collection cannot be deleted.")
		}
		orphaned, lErr := s.worksLeavingTheLibrary(ctx, token, folderID)
		if lErr != nil {
			return nil, kernel.UpstreamProblem(lErr, true)
		}
		if dErr := s.catalog.DeleteFolder(ctx, token, folderID); dErr != nil {
			return nil, kernel.UpstreamProblem(dErr, true)
		}
		s.folderDeleteSideEffects(ctx, orphaned)
		s.feedCollectionWithdrawn(ctx, folderID)
		return &kernel.NoContentOutput{}, nil
	}
	if !errors.Is(err, catalogclient.ErrNotFound) {
		return nil, kernel.UpstreamProblem(err, false)
	}
	if !user.Can(perm.CollectionDeleteAny) {
		return nil, httpapi.NotFound()
	}
	if dErr := s.catalog.ModerateDeleteFolder(ctx, token, folderID); dErr != nil {
		return nil, kernel.UpstreamProblem(dErr, false)
	}
	s.feedCollectionWithdrawn(ctx, folderID)
	return &kernel.NoContentOutput{}, nil
}

// visibleFolder tries the public lane first even when the viewer owns the
// folder, and hands back no token for a public folder. A public folder is
// public to its owner too, and reading it with their token is what walked
// 3,560 items through /v2/me/folders/{id}/items on every page of
// /galgame/collection/4535 and spent user 90769's 10k/day quota (2026-09-20).
func (s *Service) visibleFolder(ctx context.Context, rawID string) (*catalogclient.Folder, string, *middleware.UserInfo, error) {
	folderID, ok := parseCollectionID(rawID)
	if !ok {
		return nil, "", nil, httpapi.NotFound()
	}
	if s.catalog == nil {
		return nil, "", nil, problem.Unavailable(kernel.ErrUnconfigured)
	}
	user := kernel.CallerUser(ctx)
	token := httpapi.AccessToken(ctx)
	folder, err := s.catalog.PublicFolder(ctx, folderID)
	if err == nil {
		return folder, "", user, nil
	}
	if !errors.Is(err, catalogclient.ErrNotFound) {
		return nil, "", nil, kernel.UpstreamProblem(err, false)
	}
	if user == nil {
		return nil, "", nil, httpapi.NotFound()
	}
	if token == "" {
		return nil, "", nil, problem.New(problem.CodeInvalidCredential, "The credential is invalid, expired, or revoked.")
	}
	folder, err = s.catalog.MyFolder(ctx, token, folderID)
	if err != nil {
		return nil, "", nil, kernel.UpstreamProblem(err, true)
	}
	return folder, token, user, nil
}

func (s *Service) checkCollectionText(ctx context.Context, text string, authorID int) (gate.Verdict, *problem.Problem) {
	if text == "" || s.check == nil {
		return gate.Allowed, nil
	}
	id := int64(authorID)
	verdict := s.check.Verdict(ctx, text, &id)
	if verdict.Decision == gate.DecisionDeny {
		return verdict, problem.New(problem.CodeContentRejected, "The trust-and-safety check refused the submitted text. Nothing was written.")
	}
	if verdict.Decision == gate.DecisionHold {
		slog.Info("trust check hold", "subject_kind", gate.SubjectKindGalgameCollection, "author_id", authorID, "matched", verdict.Matched)
	}
	return verdict, nil
}

func derefOr(p *string, fallback string) string {
	if p == nil {
		return fallback
	}
	return *p
}

func tagStrings(tags *[]collectionrepr.CollectionTag) *[]string {
	if tags == nil {
		return nil
	}
	out := make([]string, 0, len(*tags))
	for _, t := range *tags {
		out = append(out, string(t))
	}
	return &out
}

func tagText(tags *[]collectionrepr.CollectionTag) string {
	if tags == nil {
		return ""
	}
	parts := make([]string, 0, len(*tags))
	for _, t := range *tags {
		parts = append(parts, string(t))
	}
	return strings.Join(parts, " ")
}
