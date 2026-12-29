package apiv1

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/markdown"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/toolset/model"
	"kun-galgame-api/internal/platform/toolset/repository"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
	"kun-galgame-api/pkg/utils"
)

func (s *Service) visibleResource(ctx context.Context, toolsetRaw, resourceRaw string) (*model.GalgameToolset, *model.GalgameToolsetResource, map[int]userclient.User, *problem.Problem) {
	row, users, p := s.visibleToolset(ctx, toolsetRaw)
	if p != nil {
		return nil, nil, nil, p
	}
	rid, ok := repr.ParsePathID(resourceRaw)
	if !ok {
		return nil, nil, nil, httpapi.NotFound()
	}
	res, err := s.store.FindResource(ctx, rid)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, nil, httpapi.NotFound()
		}
		return nil, nil, nil, problem.Internal(err)
	}
	if res.ToolsetID != row.ID {
		return nil, nil, nil, httpapi.NotFound()
	}
	more, p := s.lookupUsers(ctx, []int{res.UserID})
	if p != nil {
		return nil, nil, nil, p
	}
	for id, u := range more {
		users[id] = u
	}
	if !userclient.Renderable(users, res.UserID) {
		return nil, nil, nil, httpapi.NotFound()
	}
	return row, res, users, nil
}

func (s *Service) getToolsetResource(ctx context.Context, in *resourceIDInput) (*resourceOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	_, res, users, p := s.visibleResource(ctx, in.ToolsetID, in.ResourceID)
	if p != nil {
		return nil, p
	}
	items, p := s.resourceSummaries(ctx, []model.GalgameToolsetResource{*res}, users, httpapi.User(ctx))
	if p != nil {
		return nil, p
	}
	if len(items) == 0 {
		return nil, httpapi.NotFound()
	}
	return &resourceOutput{Body: items[0]}, nil
}

func (s *Service) getToolsetResourceSource(ctx context.Context, in *resourceIDInput) (*resourceSourceOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	user, p := s.requireActive(ctx)
	if p != nil {
		return nil, p
	}
	_, res, _, p := s.visibleResource(ctx, in.ToolsetID, in.ResourceID)
	if p != nil {
		return nil, p
	}
	if !canEditResource(res.UserID, user) {
		return nil, httpapi.PermissionRequired()
	}
	out := ToolsetResourceSource{
		Object: "toolset_resource_source", ResourceID: repr.ID(res.ID),
		ExtractionCode: res.Code, ArchivePassword: res.Password,
	}
	if res.Type != "s3" {
		size := res.Size
		out.SizeLabel = &size
		if res.Content != "" {
			link := res.Content
			out.LinkURL = &link
		}
	}
	if res.Note != "" {
		note := res.Note
		out.Note = &note
	}
	return &resourceSourceOutput{Body: out}, nil
}

func (s *Service) createToolsetResource(ctx context.Context, in *createResourceInput) (*createResourceOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	user, p := s.requireActive(ctx)
	if p != nil {
		return nil, p
	}
	toolset, _, p := s.visibleToolset(ctx, in.ToolsetID)
	if p != nil {
		return nil, p
	}
	body := in.Body
	if fields := resourceCreateErrors(body); len(fields) > 0 {
		return nil, httpapi.ValidationFailed(fields...)
	}

	row := model.GalgameToolsetResource{
		ToolsetID: toolset.ID,
		UserID:    user.ID,
		Note:      markdown.NormalizeStoredContent(deref(body.Note)),
		Code:      deref(body.ExtractionCode),
		Password:  deref(body.ArchivePassword),
	}
	var modParts []string
	if body.ResourceType == "file" {
		up, p := s.ownedCompletedUpload(ctx, toolset.ID, user.ID, deref(body.ArtifactID))
		if p != nil {
			return nil, p
		}
		row.Type = "s3"
		row.ArtifactUUID = up.ArtifactUUID
		row.Size = strconv.FormatInt(up.FileSize, 10)
		row.Content = ""
	} else {
		url := strings.TrimSpace(deref(body.URL))
		row.Type = "user"
		row.Content = url
		row.Size = deref(body.SizeLabel)
		modParts = append(modParts, url)
	}
	if row.Note != "" {
		modParts = append(modParts, row.Note)
	}
	moderation := gate.ComposeText(modParts...)
	verdict, p := s.rejectContent(ctx, moderation, user.ID)
	if p != nil {
		return nil, p
	}
	if err := s.store.CreateResource(ctx, &row); err != nil {
		if database.IsUniqueViolation(err) {
			if body.ResourceType == "file" {
				return nil, alreadyExists("/artifact_id")
			}
			return nil, alreadyExists("/link_url")
		}
		return nil, problem.Internal(err)
	}
	s.pushPoints(user.ID, row.ID, 3, moemoepoint.ReasonContentApproved, "resource_create", "toolset_resource")
	s.scan.ScanBg(gate.SubjectKindToolsetResource, strconv.Itoa(row.ID), moderation, int64(user.ID), verdict.Skipped)
	fresh, err := s.store.FindResource(ctx, row.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	users, p := s.lookupUsers(ctx, []int{fresh.UserID})
	if p != nil {
		return nil, p
	}
	items, p := s.resourceSummaries(ctx, []model.GalgameToolsetResource{*fresh}, users, user)
	if p != nil {
		return nil, p
	}
	loc := "/api/v1/toolsets/" + strconv.Itoa(toolset.ID) + "/resources/" + strconv.Itoa(fresh.ID)
	return &createResourceOutput{Location: loc, Body: items[0]}, nil
}

func (s *Service) updateToolsetResource(ctx context.Context, in *patchResourceInput) (*resourceOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	user, p := s.requireActive(ctx)
	if p != nil {
		return nil, p
	}
	_, res, users, p := s.visibleResource(ctx, in.ToolsetID, in.ResourceID)
	if p != nil {
		return nil, p
	}
	if !canEditResource(res.UserID, user) {
		return nil, httpapi.PermissionRequired()
	}
	patch := in.Body
	if patch.URL == nil && patch.SizeLabel == nil && patch.ExtractionCode == nil && patch.ArchivePassword == nil && patch.Note == nil {
		items, p := s.resourceSummaries(ctx, []model.GalgameToolsetResource{*res}, users, user)
		if p != nil {
			return nil, p
		}
		return &resourceOutput{Body: items[0]}, nil
	}
	var errs []problem.FieldError
	file := res.Type == "s3"
	if file {
		if patch.URL != nil {
			errs = append(errs, immutable("/link_url"))
		}
		if patch.ExtractionCode != nil {
			errs = append(errs, immutable("/extraction_code"))
		}
		if patch.SizeLabel != nil {
			errs = append(errs, immutable("/size_label"))
		}
	}
	fields := map[string]any{}
	var modParts []string
	if !file && patch.URL != nil {
		url := strings.TrimSpace(*patch.URL)
		if url == "" {
			errs = append(errs, tooShort("/link_url", 1))
		} else if utf8.RuneCountInString(url) > maxURL {
			errs = append(errs, httpapi.TooLong("/link_url", maxURL))
		} else if !utils.IsDownloadLink(url) {
			errs = append(errs, invalidFormat("/link_url", "must be a download link"))
		} else {
			fields["content"] = url
			modParts = append(modParts, url)
		}
	}
	if !file && patch.ExtractionCode != nil {
		if utf8.RuneCountInString(*patch.ExtractionCode) > maxNote {
			errs = append(errs, httpapi.TooLong("/extraction_code", maxNote))
		} else {
			fields["code"] = *patch.ExtractionCode
		}
	}
	if !file && patch.SizeLabel != nil {
		if utf8.RuneCountInString(*patch.SizeLabel) > maxSizeLabel {
			errs = append(errs, httpapi.TooLong("/size_label", maxSizeLabel))
		} else {
			fields["size"] = *patch.SizeLabel
		}
	}
	if patch.ArchivePassword != nil {
		if utf8.RuneCountInString(*patch.ArchivePassword) > maxNote {
			errs = append(errs, httpapi.TooLong("/archive_password", maxNote))
		} else {
			fields["password"] = *patch.ArchivePassword
		}
	}
	if patch.Note != nil {
		if utf8.RuneCountInString(*patch.Note) > maxNote {
			errs = append(errs, httpapi.TooLong("/note", maxNote))
		} else {
			note := markdown.NormalizeStoredContent(*patch.Note)
			fields["note"] = note
			modParts = append(modParts, note)
		}
	}
	if len(errs) > 0 {
		return nil, httpapi.ValidationFailed(errs...)
	}
	moderation := gate.ComposeText(modParts...)
	var verdict gate.Verdict
	if len(modParts) > 0 {
		v, p := s.rejectContent(ctx, moderation, res.UserID)
		if p != nil {
			return nil, p
		}
		verdict = v
	}
	now := time.Now()
	fields["edited"] = now
	fields["updated"] = now
	if err := s.store.PatchResource(ctx, res.ID, fields); err != nil {
		if database.IsUniqueViolation(err) {
			return nil, alreadyExists("/link_url")
		}
		return nil, problem.Internal(err)
	}
	if len(modParts) > 0 {
		s.scan.ScanBg(gate.SubjectKindToolsetResource, strconv.Itoa(res.ID), moderation, int64(res.UserID), verdict.Skipped)
	}
	fresh, err := s.store.FindResource(ctx, res.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	items, p := s.resourceSummaries(ctx, []model.GalgameToolsetResource{*fresh}, users, user)
	if p != nil {
		return nil, p
	}
	return &resourceOutput{Body: items[0]}, nil
}

func (s *Service) deleteToolsetResource(ctx context.Context, in *resourceIDInput) (*noContentOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	user, p := s.requireActive(ctx)
	if p != nil {
		return nil, p
	}
	_, res, _, p := s.visibleResource(ctx, in.ToolsetID, in.ResourceID)
	if p != nil {
		return nil, p
	}
	if !canDeleteResource(res.UserID, user) {
		return nil, httpapi.PermissionRequired()
	}
	if p := s.deleteFileObjects(ctx, []model.GalgameToolsetResource{*res}); p != nil {
		return nil, p
	}
	if err := s.store.DeleteResource(ctx, res.ID); err != nil {
		return nil, problem.Internal(err)
	}
	s.pushPoints(res.UserID, res.ID, -3, moemoepoint.ReasonContentRemoved, "resource_delete", "toolset_resource")
	return &noContentOutput{}, nil
}

func (s *Service) createToolsetDownload(ctx context.Context, in *resourceIDInput) (*downloadOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	_, res, _, p := s.visibleResource(ctx, in.ToolsetID, in.ResourceID)
	if p != nil {
		return nil, p
	}
	out := ToolsetDownload{
		Object:          "toolset_download",
		ExtractionCode:  res.Code,
		ArchivePassword: res.Password,
	}
	switch {
	case res.Type == "s3" && res.ArtifactUUID != "":
		if nilIface(s.artifact) {
			return nil, problem.Unavailable(errUnconfigured)
		}
		dl, err := s.artifact.Download(ctx, res.ArtifactUUID)
		if err != nil {
			return nil, problem.Unavailable(err)
		}
		out.URL = &dl.Url
		if dl.ExpiresAt != nil {
			out.ExpiresAt = parseInstant(*dl.ExpiresAt)
		}
	case res.Type != "s3" && res.Content != "":
		link := res.Content
		out.URL = &link
	}
	if out.URL == nil {
		return &downloadOutput{Body: out}, nil
	}
	if err := s.store.IncrementDownload(ctx, res.ID); err != nil {
		return nil, problem.Internal(err)
	}
	return &downloadOutput{Body: out}, nil
}

func (s *Service) ownedCompletedUpload(ctx context.Context, toolsetID, userID int, uuid string) (*model.ToolsetUpload, *problem.Problem) {
	if uuid == "" {
		return nil, httpapi.ValidationFailed(requiredField("/artifact_id"))
	}
	up, err := s.store.FindUpload(ctx, toolsetID, uuid)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, httpapi.ValidationFailed(unknownRef("/artifact_id"))
		}
		return nil, problem.Internal(err)
	}
	if up.UserID != userID || up.CompletedAt == nil {
		return nil, httpapi.ValidationFailed(unknownRef("/artifact_id"))
	}
	return up, nil
}

func resourceCreateErrors(body ToolsetResourceCreate) []problem.FieldError {
	var errs []problem.FieldError
	switch body.ResourceType {
	case "file":
		if body.URL != nil {
			errs = append(errs, inconsistent("/link_url", "/toolset_resource_type"))
		}
		if body.SizeLabel != nil {
			errs = append(errs, inconsistent("/size_label", "/toolset_resource_type"))
		}
		if body.ArtifactID == nil || strings.TrimSpace(*body.ArtifactID) == "" {
			errs = append(errs, requiredField("/artifact_id"))
		}
	case "link":
		if body.ArtifactID != nil {
			errs = append(errs, inconsistent("/artifact_id", "/toolset_resource_type"))
		}
		if body.URL == nil || strings.TrimSpace(*body.URL) == "" {
			errs = append(errs, requiredField("/link_url"))
		} else if utf8.RuneCountInString(*body.URL) > maxURL {
			errs = append(errs, httpapi.TooLong("/link_url", maxURL))
		} else if !utils.IsDownloadLink(strings.TrimSpace(*body.URL)) {
			errs = append(errs, invalidFormat("/link_url", "must be a download link"))
		}
		if body.SizeLabel == nil {
			errs = append(errs, requiredField("/size_label"))
		} else if utf8.RuneCountInString(*body.SizeLabel) > maxSizeLabel {
			errs = append(errs, httpapi.TooLong("/size_label", maxSizeLabel))
		}
	}
	if body.ExtractionCode != nil && utf8.RuneCountInString(*body.ExtractionCode) > maxNote {
		errs = append(errs, httpapi.TooLong("/extraction_code", maxNote))
	}
	if body.ArchivePassword != nil && utf8.RuneCountInString(*body.ArchivePassword) > maxNote {
		errs = append(errs, httpapi.TooLong("/archive_password", maxNote))
	}
	if body.Note != nil && utf8.RuneCountInString(*body.Note) > maxNote {
		errs = append(errs, httpapi.TooLong("/note", maxNote))
	}
	return errs
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
